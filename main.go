package main

import (
	"ahsan_payverificator/database"
	"ahsan_payverificator/routes"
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

	routes.DefineApiRoute(api)
	server := echo.New()
	server.Any("/*", func(c echo.Context) (err error) {
		req := c.Request()
		res := c.Response()
		if req.URL.Path[:4] == "/api" {
			api.ServeHTTP(res, req)
		}

		return
	})
	server.Logger.Fatal(server.Start(":1200"))

}

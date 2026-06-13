package cmd

import (
	"Ecommerce/config"
	"Ecommerce/infra/db"
	"Ecommerce/repo"
	"Ecommerce/rest"
	"Ecommerce/rest/handlers/products"
	user "Ecommerce/rest/handlers/users"
	"Ecommerce/rest/middlewares"
	"fmt"
	"os"
)

func Server() {
	cnf := config.GetConfig()

	dbCon, err := db.NewConnection()
	if err != nil {
		fmt.Printf("Database connection failed: %v\n", err)
		os.Exit(1)
	}



	productRepo := repo.NewProductRepo(dbCon)
	userRepo := repo.NewUserRepo(dbCon)

	mw := middlewares.NewMiddlewares(cnf)
	productHandler := products.NewHandler(mw, productRepo)
	userHandler := user.NewHandler(*cnf, userRepo)

	server := rest.NewServer(
		cnf,
		productHandler,
		userHandler,
	)

	fmt.Println("Server is starting...")

	server.Start()
}

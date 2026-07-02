package cmd

import (
	"Ecommerce/config"
	"Ecommerce/infra/db"
	proRepo "Ecommerce/repository/product"
	usr "Ecommerce/repository/user"
	prohd "Ecommerce/rest/handlers/product"
	usrhd "Ecommerce/rest/handlers/user"
	"Ecommerce/rest/middlewares"
	"Ecommerce/routes"
	proSr "Ecommerce/service/product"
	usrSr "Ecommerce/service/user"
	"fmt"
	"net/http"
	"os"
	"time"
)

func Server() {
	cnf := config.GetConfig()

	// Database Connection
	dbCon, err := db.NewConnection(*cnf.DB)
	if err != nil {
		fmt.Printf("Database connection failed: %v\n", err)
		os.Exit(1)
	}

	err = db.MigrateDB(dbCon, "./migrations")

	if err != nil {
		fmt.Printf("Migration failed: %v\n", err)
		os.Exit(1)
	}

	// Repository + Service + Handler
	userRepo := usr.NewUserRepository(dbCon)
	userService := usrSr.NewUserService(userRepo, cnf)
	userHandler := usrhd.NewUserHandler(userService)

	// product
	productRepo := proRepo.NewProductRepository(dbCon)
	productService := proSr.NewProductService(productRepo)
	productHandler := prohd.NewProductHandler(productService)

	// Middleware Manager
	mw := middlewares.NewManager(cnf)

	// Global Middleware
	mw.Use(
		middlewares.Recovery,
		middlewares.CORSMiddleware,
		middlewares.Logger,
		middlewares.NewRateLimiter(1*time.Minute, 100).Limit,
	)
	// Routes
	mux := http.NewServeMux()

	routes.RegisterUserRoutes(mux, userHandler, mw)
	// Product Routes
	routes.RegisterProductRoutes(mux, productHandler, mw)

	fmt.Println(" Server running on ", cnf.HttpPort)

	err = http.ListenAndServe(fmt.Sprintf(":%d", cnf.HttpPort), mux)
	if err != nil {
		fmt.Println("Server failed to start:", err)
	}
}

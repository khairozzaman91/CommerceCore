package rest

import (
	"Ecommerce/config"
	"Ecommerce/rest/handlers/products"
	user "Ecommerce/rest/handlers/users"
	"Ecommerce/rest/middlewares"
	"fmt"
	"net/http"
)

type Server struct {
	cnf         *config.Config
	prodHandler *products.Handler
	userHandler *user.Handler
}

func NewServer(
	cnf *config.Config,
	prodHandler *products.Handler,
	userHandler *user.Handler,
) *Server {
	return &Server{
		cnf:         cnf,
		prodHandler: prodHandler,
		userHandler: userHandler,
	}
}

func (server *Server) Start() {
	mux := http.NewServeMux()
	mngr := middlewares.NewManager()
	mngr.Use(
		middlewares.CORSMiddleware,
		middlewares.Logger,
	)

	server.prodHandler.RegisterRoutes(mux, mngr)
	server.userHandler.RegisterRoutes(mux, mngr)

	//RegisterRoutes(mux, mngr)

	fmt.Printf("Server running on port %d...\n", server.cnf.HttpPort)

	wrappedMux := mngr.CreateChain(mux)

	address := fmt.Sprintf(":%d", server.cnf.HttpPort)

	err := http.ListenAndServe(address, wrappedMux)
	if err != nil {
		fmt.Printf("Server failed to start: %v\n", server.cnf.HttpPort)
		return
	}
}

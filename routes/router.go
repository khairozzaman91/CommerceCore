package routes

import (
	"Ecommerce/rest/handlers/user"
	"Ecommerce/rest/middlewares"
	"net/http"
)

func RegisterUserRoutes(mux *http.ServeMux, userHandler user.UserHandler, manager *middlewares.Manager) {

	mux.Handle("POST /users", manager.With(
		http.HandlerFunc(userHandler.CreateUser),
	))

	mux.Handle("POST /users/login", manager.With(
		http.HandlerFunc(userHandler.Login),
		// middlewares.Authorization(manager.Cnf),
	))

	mux.Handle("GET /users/{id}", manager.With(
		http.HandlerFunc(userHandler.GetByID),
		// middlewares.Authorization(manager.Cnf),
	))
}

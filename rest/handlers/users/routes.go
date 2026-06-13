package user

import (
	"Ecommerce/rest/middlewares"
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux, manager *middlewares.Manager) {
	mux.Handle(
		"POST /users",
		http.HandlerFunc(
			h.CreateUser,
		),
	)

	mux.Handle(
		"POST /users/login",
		http.HandlerFunc(h.Login),
	)

	mux.Handle(
		"PUT /users/{id}",
		http.HandlerFunc(h.UpdateUser),
	)
	
	mux.Handle(
		"DELETE /users/{id}",
		http.HandlerFunc(h.DeleteUser),
	)
}

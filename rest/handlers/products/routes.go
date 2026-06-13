package products

import (
	"Ecommerce/rest/middlewares"
	"net/http"
)

func (handlers *Handler) RegisterRoutes(mux *http.ServeMux, manager *middlewares.Manager) {

	mux.Handle(
		"GET /products",
		http.HandlerFunc(handlers.GetProducts),
	)

	mux.Handle(
		"POST /products",
		manager.With(
			http.HandlerFunc(handlers.CreateProducts),
			handlers.middlewares.Authorization,
		),
	)

	mux.Handle(
		"GET /products/{id}",
		http.HandlerFunc(handlers.GetProductById),
	)

	mux.Handle(
		"PUT /products/{id}",
		manager.With(
			http.HandlerFunc(handlers.UpdateProductPUT),
			handlers.middlewares.Authorization,
		),
	)

	mux.Handle(
		"PATCH /products/{id}",
		manager.With(
			http.HandlerFunc(handlers.UpdateProductsPatch),
			handlers.middlewares.Authorization,
		),
	)

	mux.Handle(
		"DELETE /products/{id}",
		manager.With(
			http.HandlerFunc(handlers.DeleteProduct),
			handlers.middlewares.Authorization,
		),
	)

	mux.Handle(
		"DELETE /products",
		manager.With(
			http.HandlerFunc(handlers.DeleteProducts),
			handlers.middlewares.Authorization,
		),
	)
}

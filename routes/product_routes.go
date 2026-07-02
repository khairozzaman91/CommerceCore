package routes

import (
	"Ecommerce/rest/handlers/product"
	"Ecommerce/rest/middlewares"
	"net/http"
)

func RegisterProductRoutes(mux *http.ServeMux, productHandler product.ProductHandler, manager *middlewares.Manager) {

	mux.Handle("POST /products", manager.With(
		http.HandlerFunc(productHandler.CreateProduct),
		middlewares.Authorization(manager.Cnf),
	))

	
	mux.Handle("GET /products", http.HandlerFunc(productHandler.GetAllProducts))
	mux.Handle("GET /products/",http.HandlerFunc(productHandler.GetProductByID))

	mux.Handle("PUT /products/", manager.With(
		http.HandlerFunc(productHandler.UpdateProduct),
		middlewares.Authorization(manager.Cnf),
	))

	mux.Handle("DELETE /products/", manager.With(
		http.HandlerFunc(productHandler.DeleteProduct),
		middlewares.Authorization(manager.Cnf),
	))
}
package products

import (
	repoPro "Ecommerce/repo"
	"Ecommerce/rest/middlewares"
)

type Handler struct {
	middlewares *middlewares.Middlewares
	productRepo repoPro.ProductRepo
}

func NewHandler(middlewares *middlewares.Middlewares, product repoPro.ProductRepo) *Handler {
	return &Handler{
		middlewares: middlewares,
		productRepo: product,
	}
}

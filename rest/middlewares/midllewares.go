package middlewares

import (
	"Ecommerce/config"
	"net/http"
)

type Middlewares struct {
	cnf *config.Config
}

func (m *Middlewares) Use(middleware func(next http.Handler) http.Handler, logger func(next http.Handler) http.Handler) {
	panic("unimplemented")
}

func NewMiddlewares(cnf *config.Config) *Middlewares {
	return &Middlewares{
		cnf: cnf,
	}
}

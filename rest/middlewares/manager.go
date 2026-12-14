package middlewares

import (
	"Ecommerce/config"
	"net/http"
)

type Middleware func(http.Handler) http.Handler

type Manager struct {
	Cnf         *config.Config
	middlewares []Middleware
}

func NewManager(cnf *config.Config) *Manager {
	return &Manager{
		Cnf:         cnf,
		middlewares: []Middleware{},
	}
}

func (m *Manager) Use(mws ...Middleware) {
	m.middlewares = append(m.middlewares, mws...)
}

func (m *Manager) CreateChain(next http.Handler) http.Handler {
	for i := len(m.middlewares) - 1; i >= 0; i-- {
		next = m.middlewares[i](next)
	}
	return next
}

func (m *Manager) With(handler http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		handler = mws[i](handler)
	}
	return m.CreateChain(handler)
}

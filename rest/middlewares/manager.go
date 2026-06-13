package middlewares

import "net/http"

type Middleware func(http.Handler) http.Handler

type Manager struct {
	globalmiddlewares []Middleware
}

func NewManager() *Manager {
	return &Manager{
		globalmiddlewares: []Middleware{},
	}
}

func (m *Manager) Use(mws ...Middleware) {
	m.globalmiddlewares = append(m.globalmiddlewares, mws...)
}

func (m *Manager) CreateChain(next http.Handler) http.Handler {
	for i := len(m.globalmiddlewares) - 1; i >= 0; i-- {
		next = m.globalmiddlewares[i](next)
	}
	return next
}

func (m *Manager) With(handler http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		handler = mws[i](handler)
	}
	return m.CreateChain(handler)
}
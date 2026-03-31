package post

import "net/http"

// specific middlewares for post domain

type SpecificPostMiddleware struct{}

func NewSpecificPostMiddleware() *SpecificPostMiddleware {
	return &SpecificPostMiddleware{}
}

func (m *SpecificPostMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// do something special here ...

		next.ServeHTTP(w, r)
	})
}

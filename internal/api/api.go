package api

import (
	"http-go/internal/services"

	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
)

type API struct {
	Router *chi.Mux
	UserService services.UserService
	ProductService services.ProductService
	Sessions *scs.SessionManager
}

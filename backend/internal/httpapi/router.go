package httpapi

import (
	"database/sql"
	"log/slog"

	"github.com/gin-gonic/gin"
)

type Deps struct {
	Logger   *slog.Logger
	SQLDB    *sql.DB
	Catalog  *CatalogHandler
	Homepage *HomepageHandler
	Auth     *AuthHandler
	Checkout *CheckoutHandler
	Orders   *OrdersHandler
}

// NewRouter wires routes and middleware. Gin's Recovery turns handler panics into 500s.
func NewRouter(d Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), requestLogger(d.Logger))

	r.GET("/healthz", healthHandler(d.SQLDB))

	api := r.Group("/api/v1", rejectCrossSiteWrites())
	d.Catalog.Register(api)
	d.Homepage.Register(api)
	d.Auth.Register(api)

	authed := api.Group("", d.Auth.RequireAuth())
	d.Auth.RegisterAuthed(authed)
	d.Checkout.Register(authed)
	d.Orders.Register(authed)

	r.NoRoute(func(c *gin.Context) {
		writeError(c, 404, "NOT_FOUND", "Route not found", nil)
	})
	return r
}

package transport

import (
	"net/http"

	"github.com/gin-contrib/cors"
	"wb-l3.7/internal/config"
	"wb-l3.7/internal/transport/http/handler/history"

	mw "wb-l3.7/internal/middleware"

	"github.com/wb-go/wbf/ginext"

	"wb-l3.7/internal/transport/http/handler/auth"
	"wb-l3.7/internal/transport/http/handler/items"
)

// Handlers groups all HTTP handlers used by the router.
type Handlers struct {
	Auth    *auth.Handler
	Items   *items.Handler
	History *history.Handler
}

func NewRouter(handlers Handlers, cfg *config.Auth, mw *mw.Container) http.Handler {
	r := ginext.New("")

	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{"http://localhost:3000"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	corsConfig.AllowCredentials = true

	r.Use(cors.New(corsConfig))

	r.POST("/user/register", handlers.Auth.Register)
	r.POST("/user/login", handlers.Auth.Login)
	r.POST("/user/refresh", handlers.Auth.Refresh)

	authRequired := mw.Auth(cfg.JWTSecret)
	onlyAdmin := mw.AdminOnly(cfg.JWTSecret)
	dispatcherOrAdmin := mw.DispatcherOrAdmin(cfg.JWTSecret)

	viewerGroup := r.Group("/viewer")
	viewerGroup.Use(authRequired)
	{
		viewerGroup.GET("/items", handlers.Items.GetItems)
		viewerGroup.GET("/profile", handlers.Items.GetUserProfile)
	}

	dispatcherGroup := r.Group("/dispatcher")
	dispatcherGroup.Use(dispatcherOrAdmin)
	{
		dispatcherGroup.POST("/items/create", handlers.Items.Create)
		dispatcherGroup.PUT("/items/update/:id", handlers.Items.Update)
		dispatcherGroup.DELETE("/items/delete/:id", handlers.Items.Delete)
		dispatcherGroup.GET("/items/history/:id", handlers.History.GetItemHistory)
	}

	adminGroup := r.Group("/admin")
	adminGroup.Use(onlyAdmin)
	{
		adminGroup.GET("/items", handlers.Items.GetItems)
		adminGroup.POST("/items/create", handlers.Items.Create)
		adminGroup.PUT("/items/update/:id", handlers.Items.Update)
		adminGroup.DELETE("/items/delete/:id", handlers.Items.Delete)
		adminGroup.GET("/items/history/:id", handlers.History.GetItemHistory)
	}
	return r
}

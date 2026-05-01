package router

import (
	"fmt"
	"go-starter/internal/config"
	"go-starter/internal/handler"
	"go-starter/internal/middleware"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type Router struct {
	cfg         *config.Config
	rdb         *redis.Client
	authHandler *handler.AuthHandler
	userHandler *handler.UserHandler
}

func NewRouter(
	cfg *config.Config,
	rdb *redis.Client,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
) *Router {
	return &Router{
		cfg:         cfg,
		rdb:         rdb,
		authHandler: authHandler,
		userHandler: userHandler,
	}
}

func (r *Router) Setup() *gin.Engine {
	if r.cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	app := gin.New() // dont use gin.Default() — we add own middleware

	// ── Global Middleware ─────────────────────
	app.Use(middleware.Logger())
	app.Use(gin.Recovery()) // recover from panics!
	app.Use(middleware.RateLimit(r.rdb, r.cfg))

	// ── CORS ──────────────────────────────────
	app.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods",
			"GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers",
			"Content-Type,Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		c.Next()
	})

	// ── Health Check ──────────────────────────
	app.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
			"app":    r.cfg.AppName,
		})
	})

	// ── Swagger UI ────────────────────────────
	app.GET("/swagger", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerHTML("/swagger/swagger.yaml")))
	})
	app.GET("/api/swagger", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger")
	})
	app.GET("/swagger/swagger.yaml", func(c *gin.Context) {
		c.File("./docs/swagger.yaml")
	})
	app.GET("/api/swagger/swagger.yaml", func(c *gin.Context) {
		c.File("./docs/swagger.yaml")
	})

	// ── API v1 ────────────────────────────────
	v1 := app.Group("/api/v1")

	// public routes — no auth needed
	auth := v1.Group("/auth")
	{
		auth.POST("/register", r.authHandler.Register)
		auth.POST("/login", r.authHandler.Login)
	}

	// protected routes — JWT required
	users := v1.Group("/users")
	users.Use(middleware.Auth(r.cfg))
	{
		users.GET("/profile", r.userHandler.GetProfile)
		users.PUT("/profile", r.userHandler.UpdateProfile)
	}

	// admin routes — JWT + admin role required
	admin := v1.Group("/admin")
	admin.Use(middleware.Auth(r.cfg))
	admin.Use(middleware.AdminOnly())
	{
		admin.GET("/users", r.userHandler.GetAllUsers)
	}

	return app
}
func swaggerHTML(specURL string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <title>go-starter Swagger UI</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@4/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@4/swagger-ui-bundle.js"></script>
  <script>
    window.ui = SwaggerUIBundle({
      url: "%s",
      dom_id: '#swagger-ui',
      presets: [SwaggerUIBundle.presets.apis],
      layout: 'BaseLayout',
    });
  </script>
</body>
</html>`, specURL)
}

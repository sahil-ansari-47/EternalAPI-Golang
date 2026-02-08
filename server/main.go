package main

import (
	"net/http"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/sahil-ansari-47/eternal/db"
	"github.com/sahil-ansari-47/eternal/handlers"
)

func main() {
	godotenv.Load(".env")
	db.InitPostgres()
	e := echo.New()
	e.Use(middleware.Recover())
	api := e.Group("/api")
	api.Use(handlers.JWTMiddleware)
	api.GET("users/me", handlers.MeHandler)
	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Health Check!")
	})
	if err := e.Start(":1323"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}

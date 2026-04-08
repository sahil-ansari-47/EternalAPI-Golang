package handlers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/sahil-ansari-47/eternal/db"
	"github.com/sahil-ansari-47/eternal/db/sqlc"
)

type LoginRequest struct {
	Username string `json:"username"`
}

type LoginResponse struct {
	Token string  `json:"token"`
	User  db.User `json:"user"`
}

func LoginHandler(c *echo.Context) error {
	var req LoginRequest

	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	if req.Username == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Username required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	q := sqlc.New(db.Postgres)

	// 1. Find user in DB
	userRow, err := q.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, "User not found")
	}

	// 2. Convert sqlc user → db.User struct
	user := db.User{
		ID:       userRow.ID.String(),
		Username: userRow.Username,
		Avatar:   userRow.Avatar,
	}

	// 3. Generate JWT
	token, err := GenerateJWT(&user)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to generate token")
	}

	// 4. Return token
	return c.JSON(http.StatusOK, LoginResponse{
		Token: token,
		User:  user,
	})
}

func LogoutHandler(c *echo.Context) error {
	auth := c.Request().Header.Get("Authorization")
	tokenStr := strings.TrimPrefix(auth, "Bearer ")

	q := sqlc.New(db.Postgres)

	err := q.RevokeToken(context.Background(), tokenStr)
	if err != nil {
		return echo.NewHTTPError(500, "Failed to revoke token")
	}

	return c.JSON(200, map[string]string{
		"message": "Logged out successfully",
	})
}

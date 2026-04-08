package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/sahil-ansari-47/eternal/db"
	"github.com/sahil-ansari-47/eternal/db/sqlc"
)

func GithubCallbackHandler(c *echo.Context) error {
	code := c.QueryParam("code")
	if code == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Missing code")
	}

	clientID := os.Getenv("GITHUB_CLIENT_ID")
	clientSecret := os.Getenv("GITHUB_CLIENT_SECRET")

	// ----------------------------------------
	// 1. Exchange code → GitHub access token
	// ----------------------------------------
	tokenReqBody := fmt.Sprintf(
		"client_id=%s&client_secret=%s&code=%s",
		clientID,
		clientSecret,
		code,
	)

	req, _ := http.NewRequest(
		"POST",
		"https://github.com/login/oauth/access_token",
		strings.NewReader(tokenReqBody),
	)

	req.Header.Set("Accept", "application/json")

	httpClient := &http.Client{Timeout: 5 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return echo.NewHTTPError(500, "OAuth exchange failed")
	}
	defer resp.Body.Close()

	var tokenRes struct {
		AccessToken string `json:"access_token"`
	}
	json.NewDecoder(resp.Body).Decode(&tokenRes)

	// ----------------------------------------
	// 2. Fetch GitHub user profile
	// ----------------------------------------
	userReq, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
	userReq.Header.Set("Authorization", "Bearer "+tokenRes.AccessToken)

	userResp, err := httpClient.Do(userReq)
	if err != nil {
		return echo.NewHTTPError(500, "GitHub user fetch failed")
	}
	defer userResp.Body.Close()

	var ghUser struct {
		Login     string `json:"login"`
		AvatarURL string `json:"avatar_url"`
	}

	json.NewDecoder(userResp.Body).Decode(&ghUser)

	// ----------------------------------------
	// 3. Upsert user into Postgres
	// ----------------------------------------
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	q := sqlc.New(db.Postgres)

	userRow, err := q.UpsertUser(ctx, sqlc.UpsertUserParams{
		Username: ghUser.Login,
		Avatar:   ghUser.AvatarURL,
	})
	if err != nil {
		return echo.NewHTTPError(500, "DB upsert failed")
	}

	// ----------------------------------------
	// 4. Generate JWT
	// ----------------------------------------
	appUser := db.User{
		ID:       userRow.ID.String(),
		Username: userRow.Username,
		Avatar:   userRow.Avatar,
	}

	jwtToken, err := GenerateJWT(&appUser)
	if err != nil {
		return echo.NewHTTPError(500, "JWT generation failed")
	}

	// ----------------------------------------
	// 5. Redirect to frontend
	// ----------------------------------------
	frontend := os.Getenv("FRONTEND_URL")

	return c.Redirect(
		http.StatusTemporaryRedirect,
		fmt.Sprintf("%s/auth/success?token=%s", frontend, jwtToken),
	)
}

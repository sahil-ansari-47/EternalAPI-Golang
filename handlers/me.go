package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v5"

	"github.com/sahil-ansari-47/eternal/db"
	"github.com/sahil-ansari-47/eternal/db/sqlc"
)

func MeHandler(c *echo.Context) error {
	id, ok := c.Get("id").(string)
	username, uOk := c.Get("username").(string)

	if !ok || !uOk {
		return echo.ErrUnauthorized
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 10*time.Second)
	defer cancel()

	q := sqlc.New(db.Postgres)

	// ----------------------------------------------------
	// 1. Fetch existing user (if any)
	// ----------------------------------------------------
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid user ID")
	}
	needsSync := false
	var oldEtag string

	existingUser, err := q.GetUserByID(ctx, pgtype.UUID{Bytes: parsedID, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			needsSync = true
		} else {
			// Real database error
			return echo.NewHTTPError(http.StatusInternalServerError, "Database error")
		}
	} else {
		oldEtag = existingUser.GithubAvatarEtag.String
		if time.Since(existingUser.UpdatedAt.Time) > 24*time.Hour {
			needsSync = true
		}
	}
	// ----------------------------------------------------
	// 2. GitHub Avatar URL + ETag check
	// ----------------------------------------------------
	imageUrl := fmt.Sprintf("https://github.com/%s.png", username)
	newEtag := oldEtag

	if needsSync {
		client := &http.Client{Timeout: 3 * time.Second}
		headRes, headErr := client.Head(imageUrl)

		if headErr == nil && headRes.StatusCode == http.StatusOK {
			newEtag = headRes.Header.Get("Etag")
		}
	}

	// ----------------------------------------------------
	// 3. Upsert user (Insert or Update)
	// ----------------------------------------------------
	updatedUser, err := q.UpsertUser(ctx, sqlc.UpsertUserParams{
		ID:               pgtype.UUID{Bytes: parsedID, Valid: true},
		Username:         username,
		Avatar:           imageUrl,
		GithubAvatarEtag: pgtype.Text{String: newEtag, Valid: newEtag != ""},
	})

	if err != nil {
		return echo.NewHTTPError(
			http.StatusInternalServerError,
			"Database sync failed",
		)
	}

	// ----------------------------------------------------
	// 4. Background update for friends avatars (optional)
	// ----------------------------------------------------
	if needsSync && oldEtag != newEtag {
		go func(targetUsername, targetAvatar string) {
			bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			// Example:
			// UPDATE friends SET avatar = $1 WHERE username = $2

			_, _ = db.Postgres.Exec(
				bgCtx,
				`UPDATE friends
				 SET avatar = $1
				 WHERE username = $2`,
				targetAvatar,
				targetUsername,
			)
		}(username, imageUrl)
	}

	return c.JSON(http.StatusOK, updatedUser)
}

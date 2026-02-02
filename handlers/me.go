package handlers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/sahil-ansari-47/eternal/db"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func MeHandler(c *echo.Context) error {
	uid, ok := c.Get("uid").(string)
	username, uOk := c.Get("username").(string)
	if !ok || !uOk {
		return echo.ErrUnauthorized
	}
	ctx, cancel := context.WithTimeout(c.Request().Context(), 10*time.Second)
	defer cancel()
	// 1. Fetch current user from DB to check last update
	var existingUser db.User
	err := db.UsersCollection.FindOne(ctx, bson.M{"uid": uid}).Decode(&existingUser)
	imageUrl := fmt.Sprintf("https://github.com/%s.png", username)
	newEtag := existingUser.GithubAvatarETag
	needsSync := err != nil || time.Since(existingUser.UpdatedAt) > 24*time.Hour
	// 2. Only check GitHub if the user is new or 24h have passed
	if needsSync {
		client := &http.Client{Timeout: 3 * time.Second}
		headRes, headErr := client.Head(imageUrl)
		if headErr == nil && headRes.StatusCode == http.StatusOK {
			newEtag = headRes.Header.Get("Etag")
		}
	}
	// 3. Update User (Upsert)
	var updatedUser db.User
	update := bson.M{
		"$set": bson.M{
			"username":         username,
			"avatar":           imageUrl,
			"githubAvatarEtag": newEtag,
			"updatedAt":        time.Now(),
		},
		"$setOnInsert": bson.M{
			"createdAt": time.Now(),
		},
	}
	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	err = db.UsersCollection.FindOneAndUpdate(ctx, bson.M{"uid": uid}, update, opts).Decode(&updatedUser)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Database sync failed")
	}
	// 4. Background update for friends list (Only if avatar changed)
	if needsSync && existingUser.GithubAvatarETag != newEtag {
		go func(targetUsername, targetAvatar string) {
			bgCtx, bgCancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer bgCancel()
			_, _ = db.UsersCollection.UpdateMany(
				bgCtx,
				bson.M{"friends.username": targetUsername},
				bson.M{"$set": bson.M{"friends.$[friend].avatar": targetAvatar}},
				options.Update().SetArrayFilters(options.ArrayFilters{
					Filters: []interface{}{bson.M{"friend.username": targetUsername}},
				}),
			)
		}(username, imageUrl)
	}

	return c.JSON(http.StatusOK, updatedUser)
}

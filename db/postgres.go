package db

import (
	"context"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Postgres *pgxpool.Pool

type User struct {
	ID               string    `json:"id"`
	Username         string    `json:"username"`
	Avatar           string    `json:"avatar"`
	Friends          []any     `json:"friends,omitempty"`
	FriendRequests   []any     `json:"friendrequests,omitempty"`
	Groups           []any     `json:"groups,omitempty"`
	GithubAvatarETag string    `json:"githubAvatarEtag,omitempty"`
	CreatedAt        time.Time `json:"createdAt,omitempty"`
	UpdatedAt        time.Time `json:"updatedAt,omitempty"`
}

func InitPostgres() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dsn := os.Getenv("POSTGRES_URI")
	if dsn == "" {
		panic("POSTGRES_URI not set")
	}

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic(err)
	}

	// Optional but nice defaults
	config.MaxConns = 10
	config.MinConns = 1
	config.MaxConnIdleTime = 5 * time.Minute
	config.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		panic(err)
	}

	// Verify connection
	if err := pool.Ping(ctx); err != nil {
		panic(err)
	}

	Postgres = pool
	println("✅ Connected to Neon Postgres")
}

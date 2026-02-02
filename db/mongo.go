package db

import (
	"context"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"os"
	"time"
)

var UsersCollection *mongo.Collection

type User struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UID              string             `bson:"uid" json:"uid"`
	Username         string             `bson:"username" json:"username"`
	Avatar           string             `bson:"avatar" json:"avatar"`
	Friends          []any              `bson:"friends,omitempty" json:"friends,omitempty"`
	FriendRequests   []any              `bson:"friendrequests,omitempty" json:"friendrequests,omitempty"`
	Groups           []any              `bson:"groups,omitempty" json:"groups,omitempty"`
	GithubAvatarETag string             `bson:"githubAvatarEtag,omitempty" json:"githubAvatarEtag,omitempty"`
	CreatedAt        time.Time          `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt        time.Time          `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

func InitMongo() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		panic("MONGO_URI not set")
	}
	clientOpts := options.Client().
		ApplyURI(uri).
		SetServerSelectionTimeout(5 * time.Second)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		panic(err)
	}
	// Ping to verify connection
	if err := client.Ping(ctx, nil); err != nil {
		panic(err)
	}
	UsersCollection = client.
		Database("eternal").
		Collection("users")
	println("✅ Connected to MongoDB Atlas")
}

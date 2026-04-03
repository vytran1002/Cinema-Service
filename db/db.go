package db

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
    Client      *mongo.Client
    UserColl    *mongo.Collection
    MovieColl   *mongo.Collection
    TicketColl  *mongo.Collection
)

func Init(ctx context.Context, mongoURI, dbName string) error {
    if mongoURI == "" {
        mongoURI = "mongodb://localhost:27017"
    }
    if dbName == "" {
        dbName = "cinema"
    }

    var err error
    Client, err = mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
    if err != nil {
        return fmt.Errorf("connect mongo: %w", err)
    }

    if err = Client.Ping(ctx, nil); err != nil {
        return fmt.Errorf("ping mongo: %w", err)
    }

    db := Client.Database(dbName)
    UserColl = db.Collection("users")
    MovieColl = db.Collection("movies")
    TicketColl = db.Collection("tickets")

    return nil
}

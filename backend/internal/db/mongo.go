package db

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

type Collections struct {
	Users            *mongo.Collection
	Versions         *mongo.Collection
	Regions          *mongo.Collection
	Footnotes        *mongo.Collection
	Allocations      *mongo.Collection
	Documents        *mongo.Collection
	Histories        *mongo.Collection
	PermissionGroups *mongo.Collection
	AuditLogs        *mongo.Collection
}

func Connect(ctx context.Context, mongoURI string, dbName string) (*mongo.Client, *mongo.Database, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, nil, fmt.Errorf("connect mongo: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		return nil, nil, fmt.Errorf("ping mongo: %w", err)
	}

	database := client.Database(dbName)
	return client, database, nil
}

func NewCollections(database *mongo.Database) *Collections {
	return &Collections{
		Users:            database.Collection("users"),
		Versions:         database.Collection("versions"),
		Regions:          database.Collection("regions"),
		Footnotes:        database.Collection("footnotes"),
		Allocations:      database.Collection("allocations"),
		Documents:        database.Collection("documents"),
		Histories:        database.Collection("search_histories"),
		PermissionGroups: database.Collection("permission_groups"),
		AuditLogs:        database.Collection("audit_logs"),
	}
}

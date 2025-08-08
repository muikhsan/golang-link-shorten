package repository

import (
	"context"
	"fmt"
	"time"

	"golang-link-shorten/internal/types"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Repository interface {
	CreateURL(ctx context.Context, url *types.URL) error
	GetURLByShortCode(ctx context.Context, shortCode string) (*types.URL, error)
	GetURLByID(ctx context.Context, id string) (*types.URL, error)
	UpdateURL(ctx context.Context, shortCode string, originalURL string) (*types.URL, error)
	DeleteURL(ctx context.Context, shortCode string) error
	IncrementAccessCount(ctx context.Context, shortCode string) error
	ShortCodeExists(ctx context.Context, shortCode string) (bool, error)
	Close() error
}

type MongoRepository struct {
	client     *mongo.Client
	database   *mongo.Database
	collection *mongo.Collection
}

func NewMongoRepository(mongoURL, databaseName string) (*MongoRepository, error) {
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(mongoURL))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(databaseName)
	collection := database.Collection("urls")

	// Create unique index on short_code
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "short_code", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	_, err = collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		return nil, fmt.Errorf("failed to create index: %w", err)
	}

	return &MongoRepository{
		client:     client,
		database:   database,
		collection: collection,
	}, nil
}

func (r *MongoRepository) CreateURL(ctx context.Context, url *types.URL) error {
	_, err := r.collection.InsertOne(ctx, url)
	if err != nil {
		return fmt.Errorf("failed to insert URL: %w", err)
	}
	return nil
}

func (r *MongoRepository) GetURLByShortCode(ctx context.Context, shortCode string) (*types.URL, error) {
	var url types.URL
	err := r.collection.FindOne(ctx, bson.M{"short_code": shortCode}).Decode(&url)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find URL by short code: %w", err)
	}
	return &url, nil
}

func (r *MongoRepository) GetURLByID(ctx context.Context, id string) (*types.URL, error) {
	var url types.URL
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&url)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find URL by ID: %w", err)
	}
	return &url, nil
}

func (r *MongoRepository) UpdateURL(ctx context.Context, shortCode string, originalURL string) (*types.URL, error) {
	update := bson.M{
		"$set": bson.M{
			"original_url": originalURL,
			"updated_at":   time.Now(),
		},
	}

	var url types.URL
	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"short_code": shortCode},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&url)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to update URL: %w", err)
	}

	return &url, nil
}

func (r *MongoRepository) DeleteURL(ctx context.Context, shortCode string) error {
	result, err := r.collection.DeleteOne(ctx, bson.M{"short_code": shortCode})
	if err != nil {
		return fmt.Errorf("failed to delete URL: %w", err)
	}

	if result.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (r *MongoRepository) IncrementAccessCount(ctx context.Context, shortCode string) error {
	update := bson.M{
		"$inc": bson.M{"access_count": 1},
	}

	_, err := r.collection.UpdateOne(ctx, bson.M{"short_code": shortCode}, update)
	if err != nil {
		return fmt.Errorf("failed to increment access count: %w", err)
	}

	return nil
}

func (r *MongoRepository) ShortCodeExists(ctx context.Context, shortCode string) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{"short_code": shortCode})
	if err != nil {
		return false, fmt.Errorf("failed to check if short code exists: %w", err)
	}
	return count > 0, nil
}

func (r *MongoRepository) Close() error {
	return r.client.Disconnect(context.Background())
}

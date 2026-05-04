package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/google/uuid"

	"books-api/internal/models"
)

type TokenRepository struct {
	col *mongo.Collection
}

func NewTokenRepository(db *mongo.Database) *TokenRepository {
	return &TokenRepository{col: db.Collection("tokens")}
}

func (r *TokenRepository) Create(token *models.Token) error {
	_, err := r.col.InsertOne(context.Background(), token)
	return err
}

func (r *TokenRepository) FindByHash(hash string) (*models.Token, error) {
	var token models.Token
	if err := r.col.FindOne(context.Background(), bson.M{"tokenHash": hash}).Decode(&token); err != nil {
		return nil, err
	}
	return &token, nil
}

func (r *TokenRepository) RevokeByID(id uuid.UUID) error {
	_, err := r.col.UpdateOne(
		context.Background(),
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"revoked": true}},
	)
	return err
}

func (r *TokenRepository) RevokeByHash(hash string) error {
	_, err := r.col.UpdateOne(
		context.Background(),
		bson.M{"tokenHash": hash},
		bson.M{"$set": bson.M{"revoked": true}},
	)
	return err
}

func (r *TokenRepository) RevokeAllByUser(userID uuid.UUID) error {
	_, err := r.col.UpdateMany(
		context.Background(),
		bson.M{"userId": userID, "revoked": false},
		bson.M{"$set": bson.M{"revoked": true}},
	)
	return err
}

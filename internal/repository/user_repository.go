package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/google/uuid"

	"books-api/internal/models"
)

type UserRepository struct {
	col *mongo.Collection
}

func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{col: db.Collection("users")}
}

func (r *UserRepository) Create(user *models.User) error {
	user.ID = uuid.New()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	_, err := r.col.InsertOne(context.Background(), user)
	return err
}

func (r *UserRepository) Save(user *models.User) error {
	user.UpdatedAt = time.Now()
	_, err := r.col.ReplaceOne(
		context.Background(),
		bson.M{"_id": user.ID},
		user,
	)
	return err
}

func (r *UserRepository) FindByID(id uuid.UUID) (*models.User, error) {
	ctx := context.Background()
	filter := bson.M{"_id": id, "deletedAt": bson.M{"$exists": false}}
	var user models.User
	if err := r.col.FindOne(ctx, filter).Decode(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	ctx := context.Background()
	filter := bson.M{"email": email, "deletedAt": bson.M{"$exists": false}}
	var user models.User
	if err := r.col.FindOne(ctx, filter).Decode(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByYandexID(yandexID string) (*models.User, error) {
	ctx := context.Background()
	filter := bson.M{"yandexId": yandexID, "deletedAt": bson.M{"$exists": false}}
	var user models.User
	if err := r.col.FindOne(ctx, filter).Decode(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UpdatePassword(userID uuid.UUID, hash, salt string) error {
	_, err := r.col.UpdateOne(
		context.Background(),
		bson.M{"_id": userID},
		bson.M{"$set": bson.M{"passwordHash": hash, "salt": salt, "updatedAt": time.Now()}},
	)
	return err
}

func (r *UserRepository) UpdateProfile(userID uuid.UUID, fields bson.M) error {
	fields["updatedAt"] = time.Now()
	_, err := r.col.UpdateOne(
		context.Background(),
		bson.M{"_id": userID},
		bson.M{"$set": fields},
	)
	return err
}

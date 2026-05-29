package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"github.com/google/uuid"

	"books-api/internal/models"
)

type FileRepository struct {
	col *mongo.Collection
}

func NewFileRepository(db *mongo.Database) *FileRepository {
	return &FileRepository{col: db.Collection("files")}
}

func (r *FileRepository) Create(f *models.File) error {
	f.ID = uuid.New()
	now := time.Now()
	f.CreatedAt = now
	f.UpdatedAt = now
	_, err := r.col.InsertOne(context.Background(), f)
	return err
}

func (r *FileRepository) FindByID(id uuid.UUID) (*models.File, error) {
	ctx := context.Background()
	var f models.File
	err := r.col.FindOne(ctx, bson.M{"_id": id, "deletedAt": bson.M{"$exists": false}}).Decode(&f)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FileRepository) SoftDelete(id uuid.UUID) error {
	now := time.Now()
	_, err := r.col.UpdateOne(
		context.Background(),
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"deletedAt": now, "updatedAt": now}},
	)
	return err
}

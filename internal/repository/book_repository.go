package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/google/uuid"

	"books-api/internal/dto"
	"books-api/internal/models"
)

type BookRepository struct {
	col *mongo.Collection
}

func NewBookRepository(db *mongo.Database) *BookRepository {
	return &BookRepository{col: db.Collection("books")}
}

type PaginatedResult struct {
	Books []models.Book
	Total int64
}

func (r *BookRepository) FindAll(userID uuid.UUID, p *dto.PaginationDTO) (*PaginatedResult, error) {
	ctx := context.Background()
	filter := bson.M{"userId": userID, "deletedAt": bson.M{"$exists": false}}

	total, err := r.col.CountDocuments(ctx, filter)
	if err != nil {
		return nil, err
	}

	skip := int64((p.Page - 1) * p.Limit)
	limit := int64(p.Limit)
	opts := options.Find().
		SetSkip(skip).
		SetLimit(limit).
		SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := r.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var books []models.Book
	if err := cursor.All(ctx, &books); err != nil {
		return nil, err
	}
	if books == nil {
		books = []models.Book{}
	}

	return &PaginatedResult{Books: books, Total: total}, nil
}

func (r *BookRepository) FindByID(id uuid.UUID) (*models.Book, error) {
	ctx := context.Background()
	filter := bson.M{"_id": id, "deletedAt": bson.M{"$exists": false}}

	var book models.Book
	if err := r.col.FindOne(ctx, filter).Decode(&book); err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *BookRepository) Create(book *models.Book) error {
	book.ID = uuid.New()
	book.CreatedAt = time.Now()
	book.UpdatedAt = time.Now()
	_, err := r.col.InsertOne(context.Background(), book)
	return err
}

func (r *BookRepository) Save(book *models.Book) error {
	book.UpdatedAt = time.Now()
	_, err := r.col.ReplaceOne(
		context.Background(),
		bson.M{"_id": book.ID},
		book,
	)
	return err
}

func (r *BookRepository) Delete(id uuid.UUID) error {
	now := time.Now()
	_, err := r.col.UpdateOne(
		context.Background(),
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"deletedAt": now}},
	)
	return err
}

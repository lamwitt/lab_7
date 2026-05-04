package models

import (
	"time"

	"github.com/google/uuid"
)

type Book struct {
	ID          uuid.UUID  `bson:"_id"                  json:"id"`
	UserID      uuid.UUID  `bson:"userId"               json:"userId"`
	Title       string     `bson:"title"                json:"title"`
	Author      string     `bson:"author"               json:"author"`
	Description string     `bson:"description"          json:"description"`
	Year        int        `bson:"year"                 json:"year"`
	CreatedAt   time.Time  `bson:"createdAt"            json:"createdAt"`
	UpdatedAt   time.Time  `bson:"updatedAt"            json:"updatedAt"`
	DeletedAt   *time.Time `bson:"deletedAt,omitempty"  json:"-"`
}

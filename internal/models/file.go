package models

import (
	"time"

	"github.com/google/uuid"
)

type File struct {
	ID           uuid.UUID  `bson:"_id"          json:"id"`
	UserID       uuid.UUID  `bson:"userId"       json:"userId"`
	OriginalName string     `bson:"originalName" json:"originalName"`
	ObjectKey    string     `bson:"objectKey"    json:"-"`
	Bucket       string     `bson:"bucket"       json:"-"`
	Size         int64      `bson:"size"         json:"size"`
	Mimetype     string     `bson:"mimetype"     json:"mimetype"`
	CreatedAt    time.Time  `bson:"createdAt"    json:"createdAt"`
	UpdatedAt    time.Time  `bson:"updatedAt"    json:"updatedAt"`
	DeletedAt    *time.Time `bson:"deletedAt,omitempty" json:"-"`
}

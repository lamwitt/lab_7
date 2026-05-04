package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID  `bson:"_id"                  json:"id"`
	Email        string     `bson:"email"                json:"email"`
	PasswordHash string     `bson:"passwordHash"         json:"-"`
	Salt         string     `bson:"salt"                 json:"-"`
	YandexID     *string    `bson:"yandexId,omitempty"   json:"-"`
	CreatedAt    time.Time  `bson:"createdAt"            json:"createdAt"`
	UpdatedAt    time.Time  `bson:"updatedAt"            json:"updatedAt"`
	DeletedAt    *time.Time `bson:"deletedAt,omitempty"  json:"-"`
}

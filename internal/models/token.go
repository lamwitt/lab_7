package models

import (
	"time"

	"github.com/google/uuid"
)

type TokenType string

const (
	AccessToken  TokenType = "access"
	RefreshToken TokenType = "refresh"
	ResetToken   TokenType = "reset"
)

type Token struct {
	ID        uuid.UUID `bson:"_id"`
	UserID    uuid.UUID `bson:"userId"`
	TokenHash string    `bson:"tokenHash"`
	Type      TokenType `bson:"type"`
	ExpiresAt time.Time `bson:"expiresAt"`
	Revoked   bool      `bson:"revoked"`
	CreatedAt time.Time `bson:"createdAt"`
}

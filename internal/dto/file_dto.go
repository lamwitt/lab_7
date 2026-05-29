package dto

import (
	"time"

	"github.com/google/uuid"
)

type FileResponseDTO struct {
	ID           uuid.UUID `json:"id"           example:"550e8400-e29b-41d4-a716-446655440000"`
	OriginalName string    `json:"originalName" example:"photo.jpg"`
	Size         int64     `json:"size"         example:"204800"`
	Mimetype     string    `json:"mimetype"     example:"image/jpeg"`
	CreatedAt    time.Time `json:"createdAt"    example:"2024-01-01T10:00:00Z"`
}

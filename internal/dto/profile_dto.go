package dto

import (
	"time"

	"github.com/google/uuid"
)

type UpdateProfileDTO struct {
	DisplayName  *string    `json:"displayName"  example:"John Doe"`
	Bio          *string    `json:"bio"          example:"Software engineer"`
	AvatarFileID *uuid.UUID `json:"avatarFileId" example:"550e8400-e29b-41d4-a716-446655440000"`
}

type ProfileResponseDTO struct {
	ID           uuid.UUID  `json:"id"                       example:"550e8400-e29b-41d4-a716-446655440000"`
	Email        string     `json:"email"                    example:"user@example.com"`
	DisplayName  string     `json:"displayName,omitempty"    example:"John Doe"`
	Bio          string     `json:"bio,omitempty"            example:"Software engineer"`
	AvatarFileID *uuid.UUID `json:"avatarFileId,omitempty"   example:"550e8400-e29b-41d4-a716-446655440000"`
	CreatedAt    time.Time  `json:"createdAt"                example:"2024-01-01T10:00:00Z"`
}

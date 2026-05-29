package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"

	"books-api/internal/cache"
	"books-api/internal/dto"
	"books-api/internal/models"
	"books-api/internal/repository"
)

var ErrAvatarOwnership = errors.New("file does not belong to user")

type ProfileService struct {
	userRepo    *repository.UserRepository
	fileService *FileService
	cache       *cache.CacheService
}

func NewProfileService(userRepo *repository.UserRepository, fileService *FileService, cache *cache.CacheService) *ProfileService {
	return &ProfileService{userRepo: userRepo, fileService: fileService, cache: cache}
}

func (s *ProfileService) GetProfile(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	return s.userRepo.FindByID(userID)
}

func (s *ProfileService) UpdateProfile(ctx context.Context, userID uuid.UUID, d *dto.UpdateProfileDTO) (*models.User, error) {
	fields := bson.M{}

	if d.DisplayName != nil {
		fields["displayName"] = *d.DisplayName
	}
	if d.Bio != nil {
		fields["bio"] = *d.Bio
	}
	if d.AvatarFileID != nil {
		file, err := s.fileService.FindByID(ctx, *d.AvatarFileID)
		if err != nil {
			return nil, ErrFileNotFound
		}
		if file.UserID != userID {
			return nil, ErrAvatarOwnership
		}
		fields["avatarFileId"] = *d.AvatarFileID
	}

	if len(fields) == 0 {
		return s.userRepo.FindByID(userID)
	}

	if err := s.userRepo.UpdateProfile(userID, fields); err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	_ = s.cache.Del(ctx, fmt.Sprintf("wp:auth:user:%s:profile", userID))

	return s.userRepo.FindByID(userID)
}

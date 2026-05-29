package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/mongo"

	"books-api/internal/cache"
	"books-api/internal/config"
	"books-api/internal/models"
	"books-api/internal/repository"
	"books-api/internal/storage"
)

var (
	ErrFileTooLarge    = errors.New("file too large")
	ErrInvalidMimetype = errors.New("invalid file type")
	ErrFileNotFound    = errors.New("file not found")
	ErrFileForbidden   = errors.New("forbidden")
)

var allowedAvatarMimes = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
	"image/jpg":  true,
}

type FileService struct {
	repo    *repository.FileRepository
	store   *storage.MinioStorage
	cache   *cache.CacheService
	cfg     *config.Config
}

func NewFileService(
	repo *repository.FileRepository,
	store *storage.MinioStorage,
	cache *cache.CacheService,
	cfg *config.Config,
) *FileService {
	return &FileService{repo: repo, store: store, cache: cache, cfg: cfg}
}

// Upload загружает файл потоком в MinIO и сохраняет метаданные в MongoDB.
func (s *FileService) Upload(ctx context.Context, userID uuid.UUID, header *multipart.FileHeader, fileReader multipart.File) (*models.File, error) {
	if header.Size > s.cfg.MaxFileSize {
		return nil, ErrFileTooLarge
	}

	mimetype := header.Header.Get("Content-Type")
	if mimetype == "" {
		mimetype = "application/octet-stream"
	}

	objectKey := fmt.Sprintf("%s/%s", userID.String(), uuid.New().String())

	// Передаём поток напрямую в MinIO — без буферизации в памяти.
	_, err := s.store.UploadFile(ctx, objectKey, io.Reader(fileReader), header.Size, mimetype)
	if err != nil {
		return nil, fmt.Errorf("upload failed: %w", err)
	}

	f := &models.File{
		UserID:       userID,
		OriginalName: header.Filename,
		ObjectKey:    objectKey,
		Bucket:       s.store.Bucket(),
		Size:         header.Size,
		Mimetype:     mimetype,
	}
	if err := s.repo.Create(f); err != nil {
		_ = s.store.DeleteFile(ctx, objectKey)
		return nil, fmt.Errorf("failed to save metadata: %w", err)
	}

	return f, nil
}

type FileStreamResult struct {
	File   *models.File
	Reader io.ReadCloser
	Size   int64
}

// GetStream возвращает поток файла. Проверяет владельца через метаданные.
func (s *FileService) GetStream(ctx context.Context, userID, fileID uuid.UUID) (*FileStreamResult, error) {
	f, err := s.getMetadata(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if f.UserID != userID {
		return nil, ErrFileForbidden
	}

	reader, stat, err := s.store.GetFileStream(ctx, f.ObjectKey)
	if err != nil {
		return nil, err
	}
	return &FileStreamResult{File: f, Reader: reader, Size: stat.Size}, nil
}

// Delete помечает файл удалённым в БД и удаляет из MinIO.
func (s *FileService) Delete(ctx context.Context, userID, fileID uuid.UUID) error {
	f, err := s.getMetadata(ctx, fileID)
	if err != nil {
		return err
	}
	if f.UserID != userID {
		return ErrFileForbidden
	}

	if err := s.repo.SoftDelete(fileID); err != nil {
		return err
	}
	_ = s.store.DeleteFile(ctx, f.ObjectKey)
	_ = s.cache.Del(ctx, fileMetaKey(fileID))
	return nil
}

// FindByID возвращает метаданные файла (для проверки владения при обновлении аватара).
func (s *FileService) FindByID(ctx context.Context, fileID uuid.UUID) (*models.File, error) {
	return s.getMetadata(ctx, fileID)
}

func (s *FileService) getMetadata(ctx context.Context, fileID uuid.UUID) (*models.File, error) {
	key := fileMetaKey(fileID)
	ttl := time.Duration(s.cfg.CacheTTL) * time.Second

	if val, err := s.cache.Get(ctx, key); err == nil {
		var f models.File
		if json.Unmarshal([]byte(val), &f) == nil {
			return &f, nil
		}
	}

	f, err := s.repo.FindByID(fileID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrFileNotFound
		}
		return nil, err
	}

	if data, err := json.Marshal(f); err == nil {
		_ = s.cache.Set(ctx, key, string(data), ttl)
	}
	return f, nil
}

func (s *FileService) ValidateAvatarMime(mimetype string) bool {
	return allowedAvatarMimes[mimetype]
}

func fileMetaKey(fileID uuid.UUID) string {
	return fmt.Sprintf("wp:files:%s:meta", fileID)
}

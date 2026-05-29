package storage

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"books-api/internal/config"
)

type MinioStorage struct {
	client *minio.Client
	bucket string
}

func NewMinioStorage(cfg *config.Config) (*MinioStorage, error) {
	client, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
		Secure: cfg.MinioUseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	ctx := context.Background()
	exists, err := client.BucketExists(ctx, cfg.MinioBucket)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.MinioBucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
		log.Printf("Bucket %q created", cfg.MinioBucket)
	}

	log.Println("MinIO connected successfully")
	return &MinioStorage{client: client, bucket: cfg.MinioBucket}, nil
}

type UploadInfo struct {
	ObjectKey string
	Size      int64
	ETag      string
}

// UploadFile загружает файл потоком — без буферизации всего файла в памяти.
func (s *MinioStorage) UploadFile(ctx context.Context, objectKey string, reader io.Reader, size int64, mimetype string) (*UploadInfo, error) {
	info, err := s.client.PutObject(ctx, s.bucket, objectKey, reader, size, minio.PutObjectOptions{
		ContentType: mimetype,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload object: %w", err)
	}
	return &UploadInfo{ObjectKey: info.Key, Size: info.Size, ETag: info.ETag}, nil
}

// GetFileStream возвращает поток для скачивания файла.
func (s *MinioStorage) GetFileStream(ctx context.Context, objectKey string) (io.ReadCloser, *minio.ObjectInfo, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get object: %w", err)
	}
	stat, err := obj.Stat()
	if err != nil {
		obj.Close()
		return nil, nil, fmt.Errorf("failed to stat object: %w", err)
	}
	return obj, &stat, nil
}

// DeleteFile удаляет объект из MinIO.
func (s *MinioStorage) DeleteFile(ctx context.Context, objectKey string) error {
	return s.client.RemoveObject(ctx, s.bucket, objectKey, minio.RemoveObjectOptions{})
}

// FileExists проверяет, существует ли объект.
func (s *MinioStorage) FileExists(ctx context.Context, objectKey string) bool {
	_, err := s.client.StatObject(ctx, s.bucket, objectKey, minio.StatObjectOptions{})
	return err == nil
}

func (s *MinioStorage) Bucket() string {
	return s.bucket
}

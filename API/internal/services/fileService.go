package services

import (
	"chatplus/pkg/minio"
	"context"
	"fmt"
	"log"
	"mime/multipart"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	minioGo "github.com/minio/minio-go/v7"
)

type FileService struct {
	minio *minio.Minio
}

func NewFileService(minio *minio.Minio) *FileService {
	return &FileService{
		minio: minio,
	}
}

func (fs *FileService) UploadFile(ctx context.Context, fileHeader *multipart.FileHeader, objectName string) error {
	// Открываем файл из multipart
	file, err := fileHeader.Open()
	if err != nil {
		return err
	}
	defer file.Close()

	// Загружаем напрямую в MinIO
	_, err = fs.minio.Client.PutObject(ctx, fs.minio.Bucket, objectName, file, fileHeader.Size, minioGo.PutObjectOptions{})
	if err != nil {
		return err
	}
	// avatar/2025/11/24

	log.Printf("Файл загружен: %s -> %s (%d байт)\n", fileHeader.Filename, objectName, fileHeader.Size)
	return nil
}

func (fs *FileService) GetFileURL(ctx context.Context, objectName string, expires time.Duration) (string, error) {
	url, err := fs.minio.Client.PresignedGetObject(ctx, fs.minio.Bucket, objectName, expires, nil)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}

func (fs *FileService) GenerateObjectName(originalName string) string {
	now := time.Now()
	ext := filepath.Ext(originalName)
	filename := uuid.New().String() + ext
	return fmt.Sprintf("%d/%02d/%02d", now.Year(), now.Month(), now.Day()) + "/" + filename
}

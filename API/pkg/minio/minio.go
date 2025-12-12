package minio

import (
	"chatplus/config"
	"context"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Minio struct {
	Client *minio.Client
	Bucket string
}

func NewMinio(conf *config.Config) (*Minio, error) {
	// Инициализация клиента
	client, err := minio.New(conf.EndpointMinio, &minio.Options{
		Creds:  credentials.NewStaticV4(conf.AccessKeyMinio, conf.SecretKeyMinio, ""),
		Secure: false,
	})
	if err != nil {
		return nil, err
	}

	return &Minio{
		Client: client,
		Bucket: conf.BucketMinio,
	}, nil
}

func (m *Minio) GetFileInfo(ctx context.Context, objectName string) (*minio.ObjectInfo, error) {
	info, err := m.Client.StatObject(ctx, m.Bucket, objectName, minio.StatObjectOptions{})
	if err != nil {
		return nil, err
	}
	return &info, nil
}

package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Dsn            string
	Token          string
	EndpointMinio  string
	AccessKeyMinio string
	SecretKeyMinio string
	BucketMinio    string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
	}

	return &Config{
		Dsn:            os.Getenv("DSN"),
		Token:          os.Getenv("TOKEN"),
		EndpointMinio:  os.Getenv("ENDPOINT_MINIO"),
		AccessKeyMinio: os.Getenv("ACCESS_KEY_MINIO"),
		SecretKeyMinio: os.Getenv("SECRET_KEY_MINIO"),
		BucketMinio:    os.Getenv("BUCKET_MINIO"),
	}
}

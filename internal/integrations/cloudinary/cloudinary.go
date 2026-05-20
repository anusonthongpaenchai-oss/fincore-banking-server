package cloudinary

import (
	"context"
	"errors"
	"mime/multipart"

	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/config"
	cld "github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

type Service struct {
	client *cld.Cloudinary
	folder string
}

func NewService(cfg *config.Config) (*Service, error) {
	if cfg.CloudinaryCloudName == "" {
		return nil, errors.New("cloudinary cloud name is required")
	}

	if cfg.CloudinaryAPIKey == "" {
		return nil, errors.New("cloudinary API key is required")
	}

	if cfg.CloudinaryAPISecret == "" {
		return nil, errors.New("cloudinary API secret is required")
	}

	client, err := cld.NewFromParams(
		cfg.CloudinaryCloudName,
		cfg.CloudinaryAPIKey,
		cfg.CloudinaryAPISecret,
	)

	if err != nil {
		return nil, err
	}

	return &Service{
		client: client,
		folder: cfg.CloudinaryFolder,
	}, nil
}

func (s *Service) UploadImage(ctx context.Context, file multipart.File, fileName string) (string, error) {
	uploadResult, err := s.client.Upload.Upload(ctx, file, uploader.UploadParams{
		Folder:   s.folder,
		PublicID: fileName,
	})

	if err != nil {
		return "", err
	}

	return uploadResult.SecureURL, nil
}

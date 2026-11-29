package service

import (
	"context"
	"go-sample-rest-api/internal/camerametadata/dto"
	"go-sample-rest-api/internal/camerametadata/model"
)

type CameraMetadataService interface {
	Create(ctx context.Context, payload dto.CameraMetadataPayload) (*model.CameraMetadata, error)
	Initialize(ctx context.Context, camID string) error
	Get(ctx context.Context, camID string) (*model.CameraMetadata, error)
	UploadImage(ctx context.Context, camID, imageID string, imageData []byte) (*model.CameraMetadata, error)
	DownloadImage(ctx context.Context, camID string) ([]byte, error)
}

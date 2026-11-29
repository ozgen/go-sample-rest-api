package repository

import (
	"context"
	"go-sample-rest-api/internal/camerametadata/model"
)

type CameraMetadataRepository interface {
	CreateCameraMetadata(ctx context.Context, camera model.CameraMetadata) (*model.CameraMetadata, error)
	GetCameraMetadataByID(ctx context.Context, camID string) (*model.CameraMetadata, error)
	UpdateCameraMetadata(ctx context.Context, camera model.CameraMetadata) (*model.CameraMetadata, error)
}

package service

import (
	"context"
	"database/sql"
	"fmt"
	"go-sample-rest-api/internal/camerametadata/dto"
	"go-sample-rest-api/internal/camerametadata/model"
	"go-sample-rest-api/internal/camerametadata/repository"
	"go-sample-rest-api/internal/customerrors"
	"go-sample-rest-api/internal/providers/storage"
	"go-sample-rest-api/logging"
	"time"

	"github.com/sirupsen/logrus"
)

type Service struct {
	repository    repository.CameraMetadataRepository
	images        storage.ImageStore
	containerName string
}

func New(repo repository.CameraMetadataRepository, images storage.ImageStore, containerName string) *Service {
	return &Service{repository: repo, images: images, containerName: containerName}
}

func (s *Service) Create(ctx context.Context, payload dto.CameraMetadataPayload) (*model.CameraMetadata, error) {
	return s.repository.CreateCameraMetadata(ctx, model.CameraMetadata{
		CameraName:      payload.CameraName,
		FirmwareVersion: payload.FirmwareVersion,
		CreatedAt:       sql.NullTime{Time: time.Now(), Valid: true},
	})
}

func (s *Service) Initialize(ctx context.Context, camID string) error {
	camera, err := s.Get(ctx, camID)
	if err != nil {
		return err
	}
	if camera.InitializedAt.Valid {
		return &customerrors.AlreadyInitError{ID: camID}
	}

	camera.InitializedAt = sql.NullTime{Time: time.Now(), Valid: true}
	_, err = s.repository.UpdateCameraMetadata(ctx, *camera)
	if err != nil {
		return fmt.Errorf("failed to update camera metadata: %v", err)
	}
	return nil
}

func (s *Service) Get(ctx context.Context, camID string) (*model.CameraMetadata, error) {
	camera, err := s.repository.GetCameraMetadataByID(ctx, camID)
	if err != nil {
		return nil, &customerrors.NotFoundError{ID: camID}
	}
	return camera, nil
}

func (s *Service) UploadImage(ctx context.Context, camID, imageID string, imageData []byte) (*model.CameraMetadata, error) {
	camera, err := s.Get(ctx, camID)
	if err != nil {
		return nil, err
	}
	if !camera.InitializedAt.Valid {
		return nil, &customerrors.NotInitError{ID: camID}
	}

	camera.ImageId = sql.NullString{String: imageID, Valid: true}
	camera.NameOfStoredPicture = sql.NullString{String: imageID, Valid: true}
	camera.ContainerName = sql.NullString{String: s.containerName, Valid: true}

	_, err = s.repository.UpdateCameraMetadata(ctx, *camera)
	if err != nil {
		return nil, fmt.Errorf("failed to update camera metadata: %v", err)
	}
	if err := s.images.UploadImage(ctx, imageID+".png", imageData); err != nil {
		return nil, fmt.Errorf("failed to upload image: %v", err)
	}

	logging.GetLogger().WithFields(logrus.Fields{"camera": camera}).Info("Image uploaded successfully")
	return camera, nil
}

func (s *Service) DownloadImage(ctx context.Context, camID string) ([]byte, error) {
	camera, err := s.Get(ctx, camID)
	if err != nil {
		return nil, err
	}
	if !camera.ImageId.Valid {
		return nil, &customerrors.NotFoundError{ID: "ImageId"}
	}

	image, err := s.images.DownloadImage(ctx, camera.ImageId.String+".png")
	if err != nil {
		return nil, fmt.Errorf("failed to download image: %v", err)
	}
	return image, nil
}

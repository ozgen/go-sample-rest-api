package repository

import (
	"context"
	"database/sql"
	"go-sample-rest-api/internal/camerametadata/model"
	"go-sample-rest-api/internal/customerrors"
	"go-sample-rest-api/internal/providers/db"
	"go-sample-rest-api/logging"

	"github.com/sirupsen/logrus"
)

type Store struct {
	db db.DB
}

func NewStore(db db.DB) *Store {
	return &Store{db: db}
}

func (s *Store) CreateCameraMetadata(ctx context.Context, camera model.CameraMetadata) (*model.CameraMetadata, error) {
	log := logging.GetLogger()
	query := `INSERT INTO camera_metadata (
        camera_name, firmware_version, created_at) VALUES ($1, $2, $3) 
        RETURNING cam_id, camera_name, firmware_version, created_at`

	var savedCamera model.CameraMetadata

	err := s.db.QueryRowContext(ctx, query, camera.CameraName, camera.FirmwareVersion, camera.CreatedAt).
		Scan(&savedCamera.CamID, &savedCamera.CameraName, &savedCamera.FirmwareVersion, &savedCamera.CreatedAt)
	if err != nil {
		log.WithFields(logrus.Fields{
			"camera": camera,
			"error":  err,
		}).Error("Error saving camera metadata")
		return nil, err
	}
	log.WithFields(logrus.Fields{
		"camera": savedCamera,
	}).Info("Camera metadata saved successfully")
	return &savedCamera, nil
}

func (s *Store) UpdateCameraMetadata(ctx context.Context, camera model.CameraMetadata) (*model.CameraMetadata, error) {
	log := logging.GetLogger()
	query := `
        UPDATE camera_metadata
        SET camera_name = $1, 
            firmware_version = $2, 
            container_name = $3, 
            name_of_stored_picture = $4, 
            created_at = $5, 
            onboarded_at = $6, 
            initialized_at = $7,
            image_id = $8
        WHERE cam_id = $9;
    `

	_, err := s.db.ExecContext(ctx, query, camera.CameraName, camera.FirmwareVersion, camera.ContainerName, camera.NameOfStoredPicture, camera.CreatedAt, camera.OnboardedAt, camera.InitializedAt, camera.ImageId, camera.CamID)
	if err != nil {
		log.WithFields(logrus.Fields{
			"camera": camera,
			"error":  err,
		}).Error("Error updating camera metadata")
		return nil, err
	}
	log.WithFields(logrus.Fields{
		"camera": camera,
	}).Info("Camera metadata updated successfully")
	return &camera, nil
}

func (s *Store) GetCameraMetadataByID(ctx context.Context, camID string) (*model.CameraMetadata, error) {
	log := logging.GetLogger()
	query := `SELECT cam_id, image_id, camera_name, firmware_version, container_name,
              name_of_stored_picture, created_at, onboarded_at, initialized_at 
              FROM camera_metadata WHERE cam_id = $1`

	row := s.db.QueryRowContext(ctx, query, camID)

	c := new(model.CameraMetadata)

	err := row.Scan(&c.CamID, &c.ImageId, &c.CameraName, &c.FirmwareVersion, &c.ContainerName,
		&c.NameOfStoredPicture, &c.CreatedAt, &c.OnboardedAt, &c.InitializedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			log.WithFields(logrus.Fields{
				"camID": camID,
			}).Error("Camera metadata not found")

			return nil, &customerrors.NotFoundError{ID: camID}
		}
		log.WithFields(logrus.Fields{
			"camID": camID,
			"error": err,
		}).Error("Error retrieving camera metadata")
		return nil, err
	}

	return c, nil
}

package service_test

import (
	"database/sql"
	"errors"
	"go-sample-rest-api/internal/camerametadata/dto"
	"go-sample-rest-api/internal/camerametadata/model"
	"go-sample-rest-api/internal/camerametadata/service"
	"go-sample-rest-api/internal/customerrors"
	repomocks "go-sample-rest-api/mocks/camerametadata/repository"
	storagemocks "go-sample-rest-api/mocks/providers/storage"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestServiceCreate(t *testing.T) {
	ctx := t.Context()
	repo := repomocks.NewMockCameraMetadataRepository(t)
	payload := dto.CameraMetadataPayload{CameraName: "camera", FirmwareVersion: "1.0"}
	saved := &model.CameraMetadata{CamID: "camera-id", CameraName: payload.CameraName, FirmwareVersion: payload.FirmwareVersion}
	repo.EXPECT().CreateCameraMetadata(ctx, mock.MatchedBy(func(camera model.CameraMetadata) bool {
		return camera.CameraName == payload.CameraName &&
			camera.FirmwareVersion == payload.FirmwareVersion &&
			camera.CreatedAt.Valid && !camera.CreatedAt.Time.IsZero()
	})).Return(saved, nil).Once()

	camera, err := service.New(repo, nil, "").Create(ctx, payload)
	require.NoError(t, err)
	require.Equal(t, saved, camera)
}

func TestServiceGet(t *testing.T) {
	ctx := t.Context()
	repo := repomocks.NewMockCameraMetadataRepository(t)
	repo.EXPECT().GetCameraMetadataByID(ctx, "missing").Return(nil, sql.ErrNoRows).Once()

	camera, err := service.New(repo, nil, "").Get(ctx, "missing")
	require.Nil(t, camera)
	var notFound *customerrors.NotFoundError
	require.ErrorAs(t, err, &notFound)
	require.Equal(t, "missing", notFound.ID)
}

func TestServiceInitialize(t *testing.T) {
	const camID = "camera-id"
	updateError := errors.New("update failed")
	for _, test := range []struct {
		name        string
		initialized bool
		lookupErr   error
		updateErr   error
	}{
		{name: "success"},
		{name: "camera missing", lookupErr: sql.ErrNoRows},
		{name: "already initialized", initialized: true},
		{name: "update failed", updateErr: updateError},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			repo := repomocks.NewMockCameraMetadataRepository(t)
			camera := &model.CameraMetadata{CamID: camID}
			if test.initialized {
				camera.InitializedAt = sql.NullTime{Time: time.Now(), Valid: true}
			}
			repo.EXPECT().GetCameraMetadataByID(ctx, camID).Return(camera, test.lookupErr).Once()
			if !test.initialized && test.lookupErr == nil {
				repo.EXPECT().UpdateCameraMetadata(ctx, mock.MatchedBy(func(candidate model.CameraMetadata) bool {
					return candidate.CamID == camID && candidate.InitializedAt.Valid && !candidate.InitializedAt.Time.IsZero()
				})).Return(nil, test.updateErr).Once()
			}

			err := service.New(repo, nil, "").Initialize(ctx, camID)
			switch {
			case test.lookupErr != nil:
				var notFound *customerrors.NotFoundError
				require.ErrorAs(t, err, &notFound)
				require.Equal(t, camID, notFound.ID)
			case test.initialized:
				var alreadyInitialized *customerrors.AlreadyInitError
				require.ErrorAs(t, err, &alreadyInitialized)
				require.Equal(t, camID, alreadyInitialized.ID)
			case test.updateErr != nil:
				require.EqualError(t, err, "failed to update camera metadata: update failed")
			default:
				require.NoError(t, err)
			}
		})
	}
}

func TestServiceUploadImage(t *testing.T) {
	const camID, imageID, container = "camera-id", "image-id", "images"
	image := []byte("image contents")
	initializedAt := sql.NullTime{Time: time.Now(), Valid: true}
	for _, test := range []struct {
		name          string
		uninitialized bool
		lookupErr     error
		updateErr     error
		uploadErr     error
		wantError     string
	}{
		{name: "success"},
		{name: "camera missing", lookupErr: sql.ErrNoRows},
		{name: "camera uninitialized", uninitialized: true},
		{name: "update failed", updateErr: errors.New("update failed"), wantError: "failed to update camera metadata: update failed"},
		{name: "upload failed", uploadErr: errors.New("upload failed"), wantError: "failed to upload image: upload failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			repo := repomocks.NewMockCameraMetadataRepository(t)
			images := storagemocks.NewMockImageStore(t)
			camera := &model.CameraMetadata{CamID: camID}
			if !test.uninitialized {
				camera.InitializedAt = initializedAt
			}
			repo.EXPECT().GetCameraMetadataByID(ctx, camID).Return(camera, test.lookupErr).Once()

			expected := model.CameraMetadata{
				CamID: camID, InitializedAt: initializedAt,
				ImageId:             sql.NullString{String: imageID, Valid: true},
				NameOfStoredPicture: sql.NullString{String: imageID, Valid: true},
				ContainerName:       sql.NullString{String: container, Valid: true},
			}
			if !test.uninitialized && test.lookupErr == nil {
				update := repo.EXPECT().UpdateCameraMetadata(ctx, expected).Return(&expected, test.updateErr).Once()
				if test.updateErr == nil {
					upload := images.EXPECT().UploadImage(ctx, imageID+".png", image).Return(test.uploadErr).Once()
					mock.InOrder(update, upload)
				}
			}

			got, err := service.New(repo, images, container).UploadImage(ctx, camID, imageID, image)
			switch {
			case test.lookupErr != nil:
				require.Nil(t, got)
				var notFound *customerrors.NotFoundError
				require.ErrorAs(t, err, &notFound)
				require.Equal(t, camID, notFound.ID)
			case test.uninitialized:
				require.Nil(t, got)
				var notInitialized *customerrors.NotInitError
				require.ErrorAs(t, err, &notInitialized)
				require.Equal(t, camID, notInitialized.ID)
			case test.wantError != "":
				require.Nil(t, got)
				require.EqualError(t, err, test.wantError)
			default:
				require.NoError(t, err)
				require.Equal(t, &expected, got)
			}
		})
	}
}

func TestServiceDownloadImage(t *testing.T) {
	const camID, imageID = "camera-id", "image-id"
	image := []byte("image contents")
	for _, test := range []struct {
		name        string
		imageExists bool
		lookupErr   error
		downloadErr error
	}{
		{name: "success", imageExists: true},
		{name: "camera missing", lookupErr: sql.ErrNoRows},
		{name: "image missing"},
		{name: "download failed", imageExists: true, downloadErr: errors.New("download failed")},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			repo := repomocks.NewMockCameraMetadataRepository(t)
			images := storagemocks.NewMockImageStore(t)
			camera := &model.CameraMetadata{CamID: camID}
			if test.imageExists {
				camera.ImageId = sql.NullString{String: imageID, Valid: true}
				images.EXPECT().DownloadImage(ctx, imageID+".png").Return(image, test.downloadErr).Once()
			}
			repo.EXPECT().GetCameraMetadataByID(ctx, camID).Return(camera, test.lookupErr).Once()

			got, err := service.New(repo, images, "").DownloadImage(ctx, camID)
			switch {
			case test.lookupErr != nil:
				require.Nil(t, got)
				var notFound *customerrors.NotFoundError
				require.ErrorAs(t, err, &notFound)
				require.Equal(t, camID, notFound.ID)
			case !test.imageExists:
				require.Nil(t, got)
				var notFound *customerrors.NotFoundError
				require.ErrorAs(t, err, &notFound)
				require.Equal(t, "ImageId", notFound.ID)
			case test.downloadErr != nil:
				require.Nil(t, got)
				require.EqualError(t, err, "failed to download image: download failed")
			default:
				require.NoError(t, err)
				require.Equal(t, image, got)
			}
		})
	}
}

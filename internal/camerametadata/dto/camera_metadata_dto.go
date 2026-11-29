package dto

import "time"

type CameraMetadataPayload struct {
	CameraName      string `json:"camera_name" validate:"required"`
	FirmwareVersion string `json:"firmware_version" validate:"required"`
} // @name types.CameraMetadataPayload

type CameraMetadataResponse struct {
	CamID           string    `json:"cam_id"`
	CameraName      string    `json:"camera_name"`
	FirmwareVersion string    `json:"firmware_version"`
	CreatedAt       time.Time `json:"createdAt"`
} // @name types.CameraMetadataResponse

type ImageUploadedResponse struct {
	CamID           string `json:"cam_id"`
	CameraName      string `json:"camera_name"`
	FirmwareVersion string `json:"firmware_version"`
	ImageId         string `json:"image_id"`
} // @name types.ImageUploadedResponse

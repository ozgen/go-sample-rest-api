package storage

import "context"

type ImageStore interface {
	UploadImage(ctx context.Context, blobName string, imageData []byte) error
	DownloadImage(ctx context.Context, blobName string) ([]byte, error)
}

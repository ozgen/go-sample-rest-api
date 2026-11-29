package storage

import (
	"context"
	"encoding/base64"
	"errors"
	"go-sample-rest-api/internal/customerrors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/Azure/azure-pipeline-go/pipeline"
	"github.com/Azure/azure-storage-blob-go/azblob"
	"github.com/stretchr/testify/require"
)

func TestNewAzureStorage(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte("test key"))

	t.Run("valid configuration", func(t *testing.T) {
		store, ok := NewAzureStorage("sample", key, "images").(*AzureStorage)
		require.True(t, ok)
		require.Equal(t, "images", store.ContainerName)
		require.Equal(t, "https://sample.blob.core.windows.net/", store.ServiceURL.String())
	})
	t.Run("invalid key", func(t *testing.T) {
		require.Nil(t, NewAzureStorage("sample", "!", "images"))
	})
	t.Run("invalid endpoint", func(t *testing.T) {
		require.Nil(t, NewAzureStorage("%zz", key, "images"))
	})
}

func TestAzureStorageUpload(t *testing.T) {
	t.Run("sends image to the blob", func(t *testing.T) {
		store := testAzureStorage(func(_ context.Context, request pipeline.Request) (pipeline.Response, error) {
			require.Equal(t, http.MethodPut, request.Method)
			require.Equal(t, "/images/photo.png", request.URL.Path)
			data, err := io.ReadAll(request.Body)
			require.NoError(t, err)
			require.Equal(t, "image data", string(data))
			return pipeline.NewHTTPResponse(&http.Response{
				StatusCode: http.StatusCreated,
				Header:     make(http.Header),
				Body:       http.NoBody,
			}), nil
		})
		require.NoError(t, store.UploadImage(t.Context(), "photo.png", []byte("image data")))
	})

	t.Run("wraps transport errors", func(t *testing.T) {
		store := testAzureStorage(failedStorageRequest)
		var storageError *customerrors.AzureStorageError
		err := store.UploadImage(t.Context(), "photo.png", []byte("image data"))
		require.ErrorAs(t, err, &storageError)
		require.Contains(t, storageError.Message, "transport failed")
	})
}

func TestAzureStorageDownload(t *testing.T) {
	t.Run("returns the image bytes", func(t *testing.T) {
		store := testAzureStorage(func(_ context.Context, request pipeline.Request) (pipeline.Response, error) {
			require.Equal(t, http.MethodGet, request.Method)
			require.Equal(t, "/images/photo.png", request.URL.Path)
			return blobResponse(io.NopCloser(strings.NewReader("image data"))), nil
		})
		data, err := store.DownloadImage(t.Context(), "photo.png")
		require.NoError(t, err)
		require.Equal(t, []byte("image data"), data)
	})

	t.Run("wraps transport errors", func(t *testing.T) {
		store := testAzureStorage(failedStorageRequest)
		data, err := store.DownloadImage(t.Context(), "photo.png")
		var storageError *customerrors.AzureStorageError
		require.ErrorAs(t, err, &storageError)
		require.Contains(t, storageError.Message, "transport failed")
		require.Nil(t, data)
	})

	t.Run("wraps body read errors", func(t *testing.T) {
		store := testAzureStorage(func(context.Context, pipeline.Request) (pipeline.Response, error) {
			return blobResponse(io.NopCloser(failedBlobReader{})), nil
		})
		data, err := store.DownloadImage(t.Context(), "photo.png")
		var storageError *customerrors.AzureStorageError
		require.ErrorAs(t, err, &storageError)
		require.Contains(t, storageError.Message, "body read failed")
		require.Nil(t, data)
	})
}

func testAzureStorage(send pipeline.PolicyFunc) *AzureStorage {
	p := azblob.NewPipeline(azblob.NewAnonymousCredential(), azblob.PipelineOptions{
		Retry: azblob.RetryOptions{MaxTries: 1},
		HTTPSender: pipeline.FactoryFunc(func(pipeline.Policy, *pipeline.PolicyOptions) pipeline.PolicyFunc {
			return send
		}),
	})
	endpoint := azblob.NewServiceURL(url.URL{Scheme: "https", Host: "storage.example"}, p)
	return &AzureStorage{ContainerName: "images", ServiceURL: &endpoint}
}

func failedStorageRequest(context.Context, pipeline.Request) (pipeline.Response, error) {
	return pipeline.NewHTTPResponse(nil), errors.New("transport failed")
}

func blobResponse(body io.ReadCloser) pipeline.Response {
	return pipeline.NewHTTPResponse(&http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       body,
	})
}

type failedBlobReader struct{}

func (failedBlobReader) Read([]byte) (int, error) {
	return 0, errors.New("body read failed")
}

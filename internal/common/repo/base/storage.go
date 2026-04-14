package base

import "github.com/tecnosam/golang-service-cookiecutter/internal/common/schemas/external"

type AbstractSecureObjectStorage interface {
	GeneratePresignedURL(
		bucketName string,
		request external.ObjectUploadRequest,
	) external.ObjectUploadURL

	GeneratePresignedDownloadURL(
		bucketName, objectKey string,
		url_ttl_seconds int32,
	) string
}

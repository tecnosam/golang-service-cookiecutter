package repo

type AbstractSecureObjectStorage interface {
	GeneratePresignedURL(bucketName, objectName, objectSize, objectType string) string
}

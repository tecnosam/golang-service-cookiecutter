package external

type ObjectUploadRequest struct {
	Name string
	Size int32  // Size in bytes
	Type string // data type of object
}

type ObjectUploadURL struct {
	Name      string
	ObjectKey string
	Bucket    string
}

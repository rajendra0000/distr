package manifest

import "errors"

var (
	ErrNameUnknown      = errors.New("unknown name")
	ErrManifestUnknown  = errors.New("unknown manifest")
	ErrTagAlreadyExists = errors.New("tag already exists")
	ErrTagInvalid       = errors.New("invalid tag")
	// ErrBlobUnknown rejects a manifest that references a blob or child manifest the pushing
	// organization does not have, which is the OCI BLOB_UNKNOWN condition for manifest uploads.
	ErrBlobUnknown = errors.New("unknown blob")
)

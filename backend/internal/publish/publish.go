// Package publish writes contract JSON files to a destination: the local filesystem in
// dev (FS), object storage in prod.
package publish

import "context"

// Publisher stores a file at path (slash-separated, relative, e.g. "v1/epl/meta.json").
type Publisher interface {
	Put(ctx context.Context, path string, body []byte, cacheControl string) error
}

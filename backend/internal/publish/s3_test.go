package publish

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type s3Request struct {
	method, path, contentType, cacheControl, auth, body string
}

// fakeS3 records requests and answers each with status.
func fakeS3(t *testing.T, status int) (*S3, *[]s3Request) {
	t.Helper()
	var (
		mu   sync.Mutex
		reqs []s3Request
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		reqs = append(reqs, s3Request{
			method:       r.Method,
			path:         r.URL.Path,
			contentType:  r.Header.Get("Content-Type"),
			cacheControl: r.Header.Get("Cache-Control"),
			auth:         r.Header.Get("Authorization"),
			body:         string(body),
		})
		mu.Unlock()
		if status != http.StatusOK {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, `<Error><Code>AccessDenied</Code><Message>denied</Message></Error>`)
			return
		}
		w.Header().Set("ETag", `"abc"`)
	}))
	t.Cleanup(srv.Close)

	p := NewS3(S3Config{
		Endpoint:        srv.URL,
		Region:          "auto",
		Bucket:          "matchday",
		AccessKeyID:     "key",
		SecretAccessKey: "secret",
	})
	return p, &reqs
}

func TestS3Put(t *testing.T) {
	p, reqs := fakeS3(t, http.StatusOK)

	err := p.Put(context.Background(), "v1/epl/meta.json", []byte(`{"a":1}`), "public, max-age=300")
	if err != nil {
		t.Fatalf("Put() error: %v", err)
	}
	if len(*reqs) != 1 {
		t.Fatalf("got %d requests, want 1", len(*reqs))
	}
	got := (*reqs)[0]
	want := s3Request{
		method:       http.MethodPut,
		path:         "/matchday/v1/epl/meta.json",
		contentType:  "application/json",
		cacheControl: "public, max-age=300",
		body:         `{"a":1}`,
	}
	if !strings.HasPrefix(got.auth, "AWS4-HMAC-SHA256 Credential=key/") {
		t.Errorf("Authorization = %q, want SigV4 with access key", got.auth)
	}
	got.auth = ""
	if got != want {
		t.Errorf("request = %+v, want %+v", got, want)
	}
}

func TestS3PutError(t *testing.T) {
	p, _ := fakeS3(t, http.StatusForbidden)

	err := p.Put(context.Background(), "v1/epl/meta.json", []byte(`{}`), "")
	if err == nil || !strings.Contains(err.Error(), "s3://matchday/v1/epl/meta.json") {
		t.Fatalf("Put() error = %v, want error naming the object", err)
	}
}

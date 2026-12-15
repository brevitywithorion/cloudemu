package gcs_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
)

// TestMultipartUploadQuotedBoundary covers the boundary forms clients send in
// the multipart/related Content-Type. gcloud (through Python's email package)
// wraps the boundary in single quotes, and real GCS accepts it.
func TestMultipartUploadQuotedBoundary(t *testing.T) {
	const boundary = "===============3139923462097642037=="

	cases := map[string]string{
		"unquoted":      boundary,
		"double quoted": `"` + boundary + `"`,
		"single quoted": "'" + boundary + "'",
	}

	for name, param := range cases {
		t.Run(name, func(t *testing.T) {
			base, hc := newRawServer(t)
			ctx := context.Background()

			mkBucket(t, base, hc, "photos")

			body := "--" + boundary + "\r\n" +
				"Content-Type: application/json\r\n\r\n" +
				`{"name":"hello.txt","contentType":"text/plain"}` + "\r\n" +
				"--" + boundary + "\r\n" +
				"Content-Type: text/plain\r\n\r\n" +
				"hi\r\n" +
				"--" + boundary + "--\r\n"

			url := base + "/upload/storage/v1/b/photos/o?alt=json&uploadType=multipart"

			req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader([]byte(body)))
			if err != nil {
				t.Fatalf("new request: %v", err)
			}

			req.Header.Set("Content-Type", "multipart/related; boundary="+param)

			resp, err := hc.Do(req)
			if err != nil {
				t.Fatalf("upload: %v", err)
			}
			defer resp.Body.Close()

			raw, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("upload status = %d, want 200; body: %s", resp.StatusCode, raw)
			}

			got := getMediaBytes(t, base, hc, "photos", "hello.txt")
			if string(got) != "hi" {
				t.Errorf("stored content = %q, want %q", got, "hi")
			}
		})
	}
}

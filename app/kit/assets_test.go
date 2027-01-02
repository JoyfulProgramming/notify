package kit_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/andybalholm/brotli"

	"notify/app/kit"
)

func getAsset(path string, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	kit.Assets().ServeHTTP(w, r)
	return w
}

func TestAssetsAreCompressed(t *testing.T) {
	want, err := os.ReadFile("assets/datastar.js")
	if err != nil {
		t.Fatal(err)
	}
	unzip := func(r io.Reader) (io.Reader, error) { return gzip.NewReader(r) }
	unbrotli := func(r io.Reader) (io.Reader, error) { return brotli.NewReader(r), nil }
	plain := func(r io.Reader) (io.Reader, error) { return r, nil }

	for _, c := range []struct {
		accept, encoding string
		decode           func(io.Reader) (io.Reader, error)
	}{
		{"gzip, deflate, br", "br", unbrotli},
		{"gzip", "gzip", unzip},
		{"br;q=0, gzip", "gzip", unzip},
		{"", "", plain},
	} {
		w := getAsset("/assets/datastar.js", map[string]string{"Accept-Encoding": c.accept})
		if got := w.Header().Get("Content-Encoding"); got != c.encoding {
			t.Errorf("%q: encoding %q, want %q", c.accept, got, c.encoding)
			continue
		}
		r, err := c.decode(bytes.NewReader(w.Body.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(r)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%q: body does not decode to the file: %v", c.accept, err)
		}
		if got := w.Header().Get("Content-Type"); got != "text/javascript; charset=utf-8" {
			t.Errorf("%q: content type %q", c.accept, got)
		}
	}
}

func TestAssetsAreRevalidatedByETag(t *testing.T) {
	first := getAsset("/assets/app.css", map[string]string{"Accept-Encoding": "br"})
	etag := first.Header().Get("ETag")
	if etag == "" {
		t.Fatal("no ETag")
	}
	again := getAsset("/assets/app.css", map[string]string{"Accept-Encoding": "br", "If-None-Match": etag})
	if again.Code != http.StatusNotModified || again.Body.Len() != 0 {
		t.Errorf("got %d with %d bytes", again.Code, again.Body.Len())
	}
	other := getAsset("/assets/app.css", map[string]string{"Accept-Encoding": "gzip", "If-None-Match": etag})
	if other.Code != http.StatusOK {
		t.Errorf("another encoding matched the ETag: %d", other.Code)
	}
}

func TestUnknownAsset(t *testing.T) {
	if w := getAsset("/assets/nope.js", nil); w.Code != http.StatusNotFound {
		t.Errorf("got %d", w.Code)
	}
}

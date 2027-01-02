package kit

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/andybalholm/brotli"
)

type asset struct {
	contentType string
	brotli      []byte
	gzip        []byte
	plain       []byte
}

// Assets serves the stylesheet and the Datastar script under /assets/,
// compressed when the browser accepts it. Browsers may keep a copy but must
// check its ETag before using it, so a new build is picked up straight away.
func Assets() http.Handler {
	assets := loadAssets()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/assets/")
		a, ok := assets[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		body := a.plain
		switch {
		case accepts(r, "br"):
			body = a.brotli
			w.Header().Set("Content-Encoding", "br")
		case accepts(r, "gzip"):
			body = a.gzip
			w.Header().Set("Content-Encoding", "gzip")
		}
		w.Header().Set("Content-Type", a.contentType)
		w.Header().Set("Vary", "Accept-Encoding")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(body)))
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
	})
}

// loadAssets compresses every embedded asset once, at startup. It panics on
// errors that only a broken build could cause.
func loadAssets() map[string]asset {
	entries, err := fs.ReadDir(files, "assets")
	if err != nil {
		panic(err)
	}
	assets := map[string]asset{}
	for _, entry := range entries {
		plain, err := fs.ReadFile(files, path.Join("assets", entry.Name()))
		if err != nil {
			panic(err)
		}
		assets[entry.Name()] = asset{
			contentType: mime.TypeByExtension(path.Ext(entry.Name())),
			brotli: compress(plain, func(w io.Writer) io.WriteCloser {
				return brotli.NewWriterLevel(w, brotli.BestCompression)
			}),
			gzip:  compress(plain, func(w io.Writer) io.WriteCloser { return gzip.NewWriter(w) }),
			plain: plain,
		}
	}
	return assets
}

func compress(plain []byte, encoder func(io.Writer) io.WriteCloser) []byte {
	var buf bytes.Buffer
	w := encoder(&buf)
	if _, err := w.Write(plain); err != nil {
		panic(err)
	}
	if err := w.Close(); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// accepts reports whether the request allows a response in this encoding.
func accepts(r *http.Request, encoding string) bool {
	for _, item := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		name, params, _ := strings.Cut(item, ";")
		if strings.TrimSpace(name) == encoding {
			q := strings.ReplaceAll(params, " ", "")
			return q != "q=0" && q != "q=0.0"
		}
	}
	return false
}

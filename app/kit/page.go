package kit

import (
	"bytes"
	"embed"
	"errors"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/starfederation/datastar-go/datastar"
)

//go:embed assets layout.html
var files embed.FS

var layout = template.Must(template.ParseFS(files, "layout.html"))

// refresh keeps idle streams from being dropped by a proxy.
const refresh = 25 * time.Second

// Assets serves the stylesheet and the Datastar script under /assets/.
func Assets() http.Handler {
	sub, err := fs.Sub(files, "assets")
	if err != nil {
		panic(err) // the directory is embedded above
	}
	return http.StripPrefix("/assets/", http.FileServerFS(sub))
}

// LivePage serves one URL two ways: a browser gets the whole page, and the
// Datastar request that page then makes gets a stream that redraws it whenever
// the read model changes. body is executed with the read model's state.
func LivePage[T any](v *ReadModel[T], title string, body *template.Template) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Vary", "Datastar-Request")
		w.Header().Set("Cache-Control", "no-store")

		changed, stop := v.Watch()
		defer stop()

		fragment, err := render(v, body)
		if err != nil {
			unavailable(w, r, err)
			return
		}
		if r.Header.Get("Datastar-Request") != "true" {
			writePage(w, title, r.URL.EscapedPath(), fragment)
			return
		}

		sse := datastar.NewSSE(w, r)
		tick := time.NewTicker(refresh)
		defer tick.Stop()
		for {
			if err := sse.PatchElements(string(fragment)); err != nil {
				return // the browser has gone
			}
			select {
			case <-r.Context().Done():
				return
			case <-changed:
			case <-tick.C:
			}
			if fragment, err = render(v, body); err != nil {
				slog.Error("stream closed", "path", r.URL.Path, "error", err)
				return
			}
		}
	})
}

func render[T any](v *ReadModel[T], body *template.Template) (template.HTML, error) {
	state, err := v.Current()
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	buf.WriteString(`<div id="view">`)
	if err := body.Execute(&buf, state); err != nil {
		return "", err
	}
	buf.WriteString(`</div>`)
	return template.HTML(buf.String()), nil // already escaped by body
}

func writePage(w http.ResponseWriter, title, path string, fragment template.HTML) {
	var buf bytes.Buffer
	err := layout.Execute(&buf, map[string]any{
		"Title": title,
		"Load":  "@get('" + template.JSEscapeString(path) + "', {retry: 'always'})",
		"Body":  fragment,
	})
	if err != nil {
		slog.Error("rendering page", "error", err)
		http.Error(w, "could not render the page", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes()) // the client may have gone
}

func unavailable(w http.ResponseWriter, r *http.Request, err error) {
	message := "This page is temporarily unavailable."
	if errors.Is(err, ErrCatchingUp) {
		message = "Still starting up. Try again shortly."
		w.Header().Set("Retry-After", "1")
	} else {
		slog.Error("page unavailable", "path", r.URL.Path, "error", err)
	}
	http.Error(w, message, http.StatusServiceUnavailable)
}

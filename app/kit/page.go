package kit

import (
	"bytes"
	"embed"
	"errors"
	"html/template"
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

// LivePage serves one URL two ways: a browser gets the whole page, and the
// Datastar request that page then makes gets a stream that redraws it whenever
// the read model changes. body is executed with the read model's state.
func LivePage[T any](v *ReadModel[T], title string, body *template.Template) http.Handler {
	return LivePageFor(v, title, body, func(state T, _ *http.Request) (T, bool) { return state, true })
}

// LivePageFor is LivePage for a URL that names part of the state, such as one
// with an ID in its path. body is executed with what find returns. If it
// returns false there is no such page.
func LivePageFor[T, P any](v *ReadModel[T], title string, body *template.Template, find func(T, *http.Request) (P, bool)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Vary", "Datastar-Request")
		w.Header().Set("Cache-Control", "no-store")

		changed, stop := v.Watch()
		defer stop()

		fragment, err := render(v, body, r, find)
		if errors.Is(err, errNoPage) {
			http.NotFound(w, r)
			return
		}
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
			if fragment, err = render(v, body, r, find); err != nil {
				slog.Error("stream closed", "path", r.URL.Path, "error", err)
				return
			}
		}
	})
}

var errNoPage = errors.New("no such page")

func render[T, P any](v *ReadModel[T], body *template.Template, r *http.Request, find func(T, *http.Request) (P, bool)) (template.HTML, error) {
	state, err := v.Current()
	if err != nil {
		return "", err
	}
	part, ok := find(state, r)
	if !ok {
		return "", errNoPage
	}
	var buf bytes.Buffer
	buf.WriteString(`<div id="view">`)
	if err := body.Execute(&buf, part); err != nil {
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

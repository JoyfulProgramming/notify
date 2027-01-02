package kit

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// Routes is where a slice declares the requests it owns, using net/http
// patterns such as "GET /projects/{projectId}".
type Routes interface {
	Handle(pattern string, h http.Handler)
}

var (
	methods   = map[string]bool{"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}
	noun      = regexp.MustCompile(`^[a-z]+(-[a-z]+)*$`)
	parameter = regexp.MustCompile(`^\{[a-z][a-zA-Z]*\}$`)
	// reserved paths belong to the app itself.
	reserved = map[string]bool{"sessions": true, "assets": true, "healthz": true}
)

// CheckPattern reports whether a pattern follows the app's URL conventions.
func CheckPattern(pattern string) error {
	method, path, ok := strings.Cut(pattern, " ")
	if !ok || !methods[method] || !strings.HasPrefix(path, "/") {
		return fmt.Errorf("route %q: want \"METHOD /path\"", pattern)
	}
	segments := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if reserved[segments[0]] {
		return fmt.Errorf("route %q: /%s belongs to the app", pattern, segments[0])
	}
	for i, s := range segments {
		isParameter := i > 0 && parameter.MatchString(s)
		if !noun.MatchString(s) && !isParameter {
			return fmt.Errorf("route %q: segment %q must be a kebab-case noun or a {camelCase} id", pattern, s)
		}
	}
	return nil
}

// Router collects the routes of every slice and rejects clashes.
type Router struct {
	mux    *http.ServeMux
	owners map[string]string
	errs   []error
}

// NewRouter returns an empty Router.
func NewRouter() *Router {
	return &Router{mux: http.NewServeMux(), owners: map[string]string{}}
}

// For returns the Routes of one slice.
func (r *Router) For(slice string) Routes { return sliceRoutes{r, slice} }

// Err reports every bad or clashing route registered so far.
func (r *Router) Err() error { return errors.Join(r.errs...) }

// ServeHTTP implements http.Handler.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) { r.mux.ServeHTTP(w, req) }

type sliceRoutes struct {
	router *Router
	slice  string
}

func (s sliceRoutes) Handle(pattern string, h http.Handler) {
	r := s.router
	if err := CheckPattern(pattern); err != nil {
		r.errs = append(r.errs, fmt.Errorf("slice %s: %w", s.slice, err))
		return
	}
	if owner, taken := r.owners[pattern]; taken {
		r.errs = append(r.errs, fmt.Errorf("route %q is claimed by both %s and %s", pattern, owner, s.slice))
		return
	}
	// ServeMux panics on patterns that overlap without either being more specific.
	defer func() {
		if p := recover(); p != nil {
			r.errs = append(r.errs, fmt.Errorf("slice %s: %v", s.slice, p))
		}
	}()
	r.mux.Handle(pattern, h)
	r.owners[pattern] = s.slice
}

// Package auth protects the whole app with one password, so that slices need
// no code for it.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	lifetime = 90 * 24 * time.Hour
	// failureDelay slows down guessing.
	failureDelay = 500 * time.Millisecond
	login        = "/sessions/new"
)

var form = template.Must(template.New("login").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Sign in to Notify</title>
  <link rel="stylesheet" href="/assets/pico.min.css">
  <link rel="stylesheet" href="/assets/app.css">
</head>
<body>
  <main class="container">
    <article class="sign-in">
    <form method="post" action="/sessions">
      <h1>Notify</h1>
      {{if .}}<p id="password-error" role="alert" class="pico-color-red-500">{{.}}</p>{{end}}
      <label for="password">Password</label>
      <input id="password" name="password" type="password" autocomplete="current-password" required autofocus{{if .}} aria-invalid="true" aria-describedby="password-error"{{end}}>
      <button type="submit">Sign in</button>
    </form>
    </article>
  </main>
</body>
</html>
`))

// Auth checks a signed cookie that the login form issues.
type Auth struct {
	password [sha256.Size]byte
	key      []byte
	cookie   string
	secure   bool
}

// New returns an Auth. secure should be true whenever browsers reach the app
// over HTTPS.
func New(password string, secure bool) *Auth {
	mac := hmac.New(sha256.New, []byte(password))
	mac.Write([]byte("notify session"))
	name := "notify_session"
	if secure {
		// The prefix stops sibling subdomains from planting this cookie.
		name = "__Host-" + name
	}
	return &Auth{password: sha256.Sum256([]byte(password)), key: mac.Sum(nil), cookie: name, secure: secure}
}

// Wrap requires a session for everything except the login form, assets and
// the health check.
func (a *Auth) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == login && r.Method == http.MethodGet:
			show(w, http.StatusOK, "")
		case r.URL.Path == "/sessions" && r.Method == http.MethodPost:
			a.signIn(w, r)
		case r.URL.Path == "/healthz" || strings.HasPrefix(r.URL.Path, "/assets/") || a.signedIn(r):
			next.ServeHTTP(w, r)
		case r.Method == http.MethodGet && r.Header.Get("Datastar-Request") != "true":
			http.Redirect(w, r, login, http.StatusSeeOther)
		default:
			http.Error(w, "sign in first", http.StatusUnauthorized)
		}
	})
}

func show(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = form.Execute(w, message) // the client may have gone
}

func (a *Auth) signIn(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	given := sha256.Sum256([]byte(r.PostFormValue("password")))
	if subtle.ConstantTimeCompare(given[:], a.password[:]) != 1 {
		time.Sleep(failureDelay)
		show(w, http.StatusUnauthorized, "That password is not right.")
		return
	}
	expires := time.Now().Add(lifetime)
	http.SetCookie(w, &http.Cookie{
		Name:     a.cookie,
		Value:    a.token(expires),
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   a.secure,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// token is "<expiry>.<signature of expiry>".
func (a *Auth) token(expires time.Time) string {
	expiry := strconv.FormatInt(expires.Unix(), 10)
	return expiry + "." + a.sign(expiry)
}

func (a *Auth) sign(s string) string {
	mac := hmac.New(sha256.New, a.key)
	mac.Write([]byte(s))
	return hex.EncodeToString(mac.Sum(nil))
}

func (a *Auth) signedIn(r *http.Request) bool {
	c, err := r.Cookie(a.cookie)
	if err != nil {
		return false
	}
	expiry, signature, ok := strings.Cut(c.Value, ".")
	if !ok || !hmac.Equal([]byte(signature), []byte(a.sign(expiry))) {
		return false
	}
	unix, err := strconv.ParseInt(expiry, 10, 64)
	return err == nil && time.Now().Unix() < unix
}

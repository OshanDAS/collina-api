package http

import (
	"net/http"
	"time"

	appConfig "github.com/OshanDAS/collina-api/config"
	"github.com/OshanDAS/collina-api/pkg/apptime"
	"github.com/OshanDAS/collina-api/repositories/domain"
	"github.com/OshanDAS/collina-api/usecases/tob"
)

// setSessionCookie sends the session token to the browser (TD §6): HttpOnly (JavaScript can't
// read it), Secure (HTTPS only), SameSite=Lax (not sent on cross-site POSTs), Path=/.
// Without "Remember me" it is a browser-session cookie; with it, it lasts until the session expires.
func setSessionCookie(w http.ResponseWriter, s *tob.NewSession) {
	if s == nil {
		return
	}
	sec := appConfig.AppConfig.Security
	c := &http.Cookie{
		Name:     sec.CookieName,
		Value:    s.Token,
		Path:     "/",
		HttpOnly: true,
		Secure:   sec.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	}
	if s.Remember {
		c.MaxAge = int(time.Until(s.ExpiresAt).Seconds())
		c.Expires = s.ExpiresAt.UTC()
	}
	http.SetCookie(w, c)
}

// clearSessionCookie tells the browser to delete the cookie.
func clearSessionCookie(w http.ResponseWriter) {
	sec := appConfig.AppConfig.Security
	http.SetCookie(w, &http.Cookie{
		Name:     sec.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   sec.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  apptime.Now().Add(-time.Hour),
	})
}

// readSessionCookie returns the raw session token, or "" when the cookie isn't there.
func readSessionCookie(r *http.Request) string {
	c, err := r.Cookie(appConfig.AppConfig.Security.CookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// refreshSessionCookie re-sends a "Remember me" cookie after its session was extended, so the
// browser's copy doesn't expire before the session does. The token itself doesn't change.
func refreshSessionCookie(w http.ResponseWriter, r *http.Request, session *domain.Session) {
	if raw := readSessionCookie(r); raw != "" {
		setSessionCookie(w, &tob.NewSession{Token: raw, Remember: true, ExpiresAt: session.ExpiresAt})
	}
}

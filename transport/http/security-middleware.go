package http

import (
	"context"
	"net"
	"net/http"
	"regexp"
	"strings"

	appConfig "github.com/OshanDAS/collina-api/config"
	"github.com/OshanDAS/collina-api/keys"
	"github.com/OshanDAS/collina-api/pkg/codes"
	"github.com/OshanDAS/collina-api/pkg/response"
	"github.com/OshanDAS/collina-api/usecases/tob"
)

// clientIP stores the visitor IP in the context (keys.ClientIP) for rate limits and the
// sessions table. Behind a proxy, the configured header (e.g. CF-Connecting-IP) is used;
// otherwise the TCP connection address.
func clientIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := ""
		if h := appConfig.AppConfig.Security.ClientIPHeader; h != "" {
			ip = strings.TrimSpace(strings.Split(r.Header.Get(h), ",")[0])
		}
		if net.ParseIP(ip) == nil {
			ip = r.RemoteAddr
			if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
				ip = host
			}
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), keys.ClientIP, ip)))
	})
}

// clientInfo collects the caller details usecases need.
func clientInfo(r *http.Request) tob.ClientInfo {
	ip, _ := r.Context().Value(keys.ClientIP).(string)
	return tob.ClientInfo{IP: ip, UserAgent: r.UserAgent()}
}

// csrfCheck rejects state-changing /v1/admin requests that don't carry the CSRF header (TD §6).
// A cross-site page can't add a custom header without a CORS preflight, which only the admin
// origin passes, so a request with the header really comes from the admin panel (or a tool).
func csrfCheck(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			if strings.HasPrefix(r.URL.Path, "/v1/admin/") && r.Header.Get(appConfig.AppConfig.Security.CSRFHeader) == "" {
				response.WriteError(r.Context(), w, http.StatusForbidden, codes.CSRFFailed, "Missing "+appConfig.AppConfig.Security.CSRFHeader+" header")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// tokenInPath matches routes that carry an emailed token in the URL.
var tokenInPath = regexp.MustCompile(`^(/v1/admin/auth/(?:token|invite)/)[^/]+`)

// redactPath hides emailed tokens so they never end up in the logs.
func redactPath(path string) string {
	return tokenInPath.ReplaceAllString(path, "${1}[redacted]")
}

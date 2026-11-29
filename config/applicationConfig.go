package config

import (
	"strings"
	"time"

	"github.com/OshanDAS/collina-api/pkg/cache"
	config "github.com/OshanDAS/collina-api/pkg/config"
	"github.com/OshanDAS/collina-api/pkg/mailer"
)

// ServiceConfig is loaded from config/service.yaml: URLs and HTTP settings for this service.
type ServiceConfig struct {
	// Public website (Next.js) and admin panel origins. The admin origin is the only one
	// allowed by CORS with credentials (cookies).
	PublicSiteURL string `yaml:"public_site_url" env:"COLLINA_PUBLIC_SITE_URL"`
	AdminURL      string `yaml:"admin_url" env:"COLLINA_ADMIN_URL"`

	// Extra origins allowed by CORS (e.g. http://localhost:5173 for local admin dev).
	CORSAllowedOrigins []string `yaml:"cors_allowed_origins" env:"COLLINA_CORS_ALLOWED_ORIGINS"`

	// Serve the OpenAPI spec at GET /openapi.json (handy for Postman/Bruno import). Off in production.
	ExposeSpec bool `yaml:"expose_spec" env:"COLLINA_EXPOSE_SPEC"`
}

// SecurityConfig is loaded from config/security.yaml: sessions, links, lockout and rate limits.
type SecurityConfig struct {
	CookieName   string `yaml:"cookie_name" env:"COLLINA_COOKIE_NAME"`
	CookieSecure bool   `yaml:"cookie_secure" env:"COLLINA_COOKIE_SECURE"`

	SessionTTL         time.Duration `yaml:"session_ttl" env:"COLLINA_SESSION_TTL"`
	SessionRememberTTL time.Duration `yaml:"session_remember_ttl" env:"COLLINA_SESSION_REMEMBER_TTL"`

	InviteTTL time.Duration `yaml:"invite_ttl" env:"COLLINA_INVITE_TTL"`
	ResetTTL  time.Duration `yaml:"reset_ttl" env:"COLLINA_RESET_TTL"`

	LoginMaxFailures   int           `yaml:"login_max_failures" env:"COLLINA_LOGIN_MAX_FAILURES"`
	LoginLockout       time.Duration `yaml:"login_lockout" env:"COLLINA_LOGIN_LOCKOUT"`
	LoginIPMaxAttempts int           `yaml:"login_ip_max_attempts" env:"COLLINA_LOGIN_IP_MAX_ATTEMPTS"`
	LoginIPWindow      time.Duration `yaml:"login_ip_window" env:"COLLINA_LOGIN_IP_WINDOW"`

	ForgotResendAfter time.Duration `yaml:"forgot_resend_after" env:"COLLINA_FORGOT_RESEND_AFTER"`
	ForgotIPMax       int           `yaml:"forgot_ip_max" env:"COLLINA_FORGOT_IP_MAX"`
	ForgotIPWindow    time.Duration `yaml:"forgot_ip_window" env:"COLLINA_FORGOT_IP_WINDOW"`

	TokenIPMax    int           `yaml:"token_ip_max" env:"COLLINA_TOKEN_IP_MAX"`
	TokenIPWindow time.Duration `yaml:"token_ip_window" env:"COLLINA_TOKEN_IP_WINDOW"`

	ClientIPHeader string `yaml:"client_ip_header" env:"COLLINA_CLIENT_IP_HEADER"`
	CSRFHeader     string `yaml:"csrf_header" env:"COLLINA_CSRF_HEADER"`
}

// ApplicationConfig holds the app-specific config sections.
type ApplicationConfig struct {
	Service  ServiceConfig
	Redis    cache.RedisConfiguration
	Security SecurityConfig
	Mail     mailer.Configuration
}

var AppConfig ApplicationConfig

// ParseApplicationConfig loads every app-specific config file.
func ParseApplicationConfig() {
	config.DefaultConfigurator.Load("service", &AppConfig.Service, func(c interface{}) {
		conf := c.(*ServiceConfig)
		if conf.AdminURL == "" || conf.PublicSiteURL == "" {
			panic("config: service.admin_url and service.public_site_url are required")
		}
		conf.AdminURL = strings.TrimRight(conf.AdminURL, "/")
		conf.PublicSiteURL = strings.TrimRight(conf.PublicSiteURL, "/")
		if config.IsProduction() {
			conf.ExposeSpec = false
		}
	})

	config.DefaultConfigurator.Load("redis", &AppConfig.Redis, func(c interface{}) {
		conf := c.(*cache.RedisConfiguration)
		if conf.Addr == "" {
			panic("config: redis.addr is required")
		}
	})

	config.DefaultConfigurator.Load("security", &AppConfig.Security, func(c interface{}) {
		conf := c.(*SecurityConfig)
		if conf.CookieName == "" || conf.CSRFHeader == "" {
			panic("config: security.cookie_name and security.csrf_header are required")
		}
		if config.IsProduction() {
			conf.CookieSecure = true
		}
		if strings.HasPrefix(conf.CookieName, "__Host-") && !conf.CookieSecure {
			panic("config: a __Host- cookie must be Secure; rename the cookie or set cookie_secure: true")
		}
		if conf.SessionTTL <= 0 || conf.SessionRememberTTL <= 0 || conf.InviteTTL <= 0 || conf.ResetTTL <= 0 {
			panic("config: security TTLs must be positive")
		}
		if conf.LoginMaxFailures < 1 || conf.LoginLockout <= 0 {
			panic("config: security.login_max_failures and login_lockout are required")
		}
	})

	config.DefaultConfigurator.Load("mail", &AppConfig.Mail, func(c interface{}) {
		conf := c.(*mailer.Configuration)
		if err := conf.Validate(); err != nil {
			panic("config: mail: " + err.Error())
		}
	})
}

// AllowedOrigins returns every origin CORS should accept.
func AllowedOrigins() []string {
	origins := []string{AppConfig.Service.AdminURL}
	return append(origins, AppConfig.Service.CORSAllowedOrigins...)
}

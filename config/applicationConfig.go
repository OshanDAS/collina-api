package config

import (
	"github.com/OshanDAS/collina-api/pkg/cache"
	config "github.com/OshanDAS/collina-api/pkg/config"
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

// ApplicationConfig holds the app-specific config sections.
type ApplicationConfig struct {
	Service ServiceConfig
	Redis   cache.RedisConfiguration
}

var AppConfig ApplicationConfig

// ParseApplicationConfig loads every app-specific config file.
func ParseApplicationConfig() {
	config.DefaultConfigurator.Load("service", &AppConfig.Service, func(c interface{}) {
		conf := c.(*ServiceConfig)
		if conf.AdminURL == "" || conf.PublicSiteURL == "" {
			panic("config: service.admin_url and service.public_site_url are required")
		}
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
}

// AllowedOrigins returns every origin CORS should accept.
func AllowedOrigins() []string {
	origins := []string{AppConfig.Service.AdminURL}
	return append(origins, AppConfig.Service.CORSAllowedOrigins...)
}

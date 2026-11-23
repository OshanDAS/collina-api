package config

import "fmt"

// AppConfiguration is the core service config from config/app.yaml.
type AppConfiguration struct {
	ServiceName string `yaml:"service_name" env:"COLLINA_SERVICE_NAME"`
	Port        int    `yaml:"port" env:"COLLINA_PORT"`
	Mode        string `yaml:"mode" env:"COLLINA_MODE"` // local | staging | production
	Version     string `yaml:"version" env:"COLLINA_VERSION"`
	Timezone    string `yaml:"timezone" env:"COLLINA_TIMEZONE"` // display time zone (data is stored in UTC)
}

// LogConfiguration is the logger config from config/logger.yaml.
type LogConfiguration struct {
	Level  string `yaml:"level" env:"COLLINA_LOG_LEVEL"`   // debug | info | warn | error
	Format string `yaml:"format" env:"COLLINA_LOG_FORMAT"` // json | text
}

var (
	AppConf AppConfiguration
	LogConf LogConfiguration
)

// ParseAppConfig loads config/app.yaml.
func ParseAppConfig() {
	DefaultConfigurator.Load("app", &AppConf, func(c interface{}) {
		conf := c.(*AppConfiguration)
		if conf.Port == 0 {
			panic("config: app.port is required")
		}
		switch conf.Mode {
		case "local", "staging", "production":
		default:
			panic(fmt.Sprintf("config: app.mode must be local, staging or production (got %q)", conf.Mode))
		}
	})
}

// InitLogConfig loads config/logger.yaml.
func InitLogConfig() {
	DefaultConfigurator.Load("logger", &LogConf, nil)
}

// IsProduction reports whether the service runs in production mode.
func IsProduction() bool { return AppConf.Mode == "production" }

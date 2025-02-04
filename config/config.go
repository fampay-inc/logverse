package config

import (
	"sync"
	"time"

	"github.com/caarlos0/env/v10"
)

const (
	LOCAL string = "local"
	PROD  string = "prod"
)

var globalConfig *Config
var initConfigOnce sync.Once

var TaskQueue string = "logverse-queue"

type Config struct {
	Name     string `env:"NAME" envDefault:"Logverse"`
	Debug    bool   `env:"DEBUG" envDefault:"false"`
	DGN      string `env:"DGN" envDefault:"PROD"`
	LogLevel string `env:"LOG_LEVEL" envDefault:"DEBUG"`
	AppEnv   string `env:"APP_ENV" envDefault:"local"`

	SentryDSN            string        `env:"SENTRY_DSN" envDefault:""`
	SentryContextTimeout time.Duration `env:"SENTRY_CONTEXT_TIMEOUT" envDefault:"5s"`
	SentryDebug          bool          `env:"SENTRY_DEBUG" envDefault:"false"`

	ClickHouseConfg struct {
		Address  string `env:"CLICKHOUSE_DB_ADDRESS" envDefault:"127.0.0.1:9000"` // ClickHouse DB Address
		Username string `env:"CLICKHOUSE_DB_USERNAME"`
		Password string `env:"CLICKHOUSE_DB_PASSWORD"`
		Database string `env:"CLICKHOUSE_DB_DATABASE" envDefault:"default"` // ClickHouse DB Database Name
	}

	TemporalAddress   string `env:"TEMPORAL_ADDRESS" envDefault:"127.0.0.1:7233"`
	TemporalNamespace string `env:"TEMPORAL_NAMESPACE" envDefault:"default"`
	Release           string
	Timezone          string `env:"TIMEZONE" envDefault:"Asia/Kolkata"` // Timezone for the service
}

func GetConfig() *Config {
	initConfigOnce.Do(func() {
		globalConfig = &Config{}
		if err := env.Parse(globalConfig); err != nil {
			panic(err)
		}
	})
	return globalConfig
}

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

type Config struct {
	Name     string `env:"NAME" envDefault:"Logverse"`
	Debug    bool   `env:"DEBUG" envDefault:"true"`
	DGN      string `env:"DGN" envDefault:"PROD"`
	LogLevel string `env:"LOG_LEVEL" envDefault:"DEBUG"`
	AppEnv   string `env:"APP_ENV" envDefault:"local"`

	SentryDSN            string        `env:"SENTRY_DSN" envDefault:"https://d5fd9c185b7e256b084cec39c15192ec@sentry.fampay.co/34"`
	SentryContextTimeout time.Duration `env:"SENTRY_CONTEXT_TIMEOUT" envDefault:"5s"`
	SentryDebug          bool          `env:"SENTRY_DEBUG" envDefault:"true"`

	ClickHouseConfg struct {
		Address  string `env:"CLICKHOUSE_DB_ADDRESS" envDefault:"127.0.0.1:19000"` // ClickHouse DB Address
		Username string `env:"CLICKHOUSE_DB_USERNAME"`
		Password string `env:"CLICKHOUSE_DB_PASSWORD"`
		Database string `env:"CLICKHOUSE_DB_DATABASE" envDefault:"logverse"` // ClickHouse DB Database Name
	}

	TemporalAddress string `env:"TEMPORAL_ADDRESS" envDefault:"127.0.0.1:7233"` // Temporal Address through which accept requests
	Release         string
	Timezone        string `env:"TIMEZONE" envDefault:"Asia/Kolkata"` // Timezone for the service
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

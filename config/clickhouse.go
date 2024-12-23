package config

import (
	"context"
	"crypto/tls"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

func GetClickhouseClient() (driver.Conn, error) {
	cfg := GetConfig()
	logger := GetLogger()
	var tlsConfig *tls.Config
	if !cfg.Debug {
		tlsConfig = &tls.Config{InsecureSkipVerify: true}
	}

	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{cfg.ClickHouseConfg.Address},
		Auth: clickhouse.Auth{
			Database: cfg.ClickHouseConfg.Database,
			Username: cfg.ClickHouseConfg.Username,
			Password: cfg.ClickHouseConfg.Password,
		},
		ClientInfo: clickhouse.ClientInfo{
			Products: []struct {
				Name    string
				Version string
			}{
				{Name: cfg.Name, Version: cfg.Release},
			},
		},
		Debug: cfg.Debug,
		TLS:   tlsConfig,
	})

	if err != nil {
		logger.Panic("Error connecting to Clickhouse - error: ", err)
		return nil, err
	}

	if err := conn.Ping(context.Background()); err != nil {
		if exception, ok := err.(*clickhouse.Exception); ok {
			logger.Panicf("Error connecting to Clickhouse [%d] %s \n%s\n", exception.Code, exception.Message, exception.StackTrace)
		}
		return nil, err
	}
	return conn, nil
}

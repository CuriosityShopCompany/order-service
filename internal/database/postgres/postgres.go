package postgres

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

func NewPostgres(ctx context.Context, cfg DBConfig) (*pgxpool.Pool, error) {
	config, parseErr := pgxpool.ParseConfig("sslmode=disable")
	if parseErr != nil {
		return nil, parseErr
	}

	port, parsePortErr := strconv.ParseUint(cfg.Port, 10, 16)
	if parsePortErr != nil {
		return nil, fmt.Errorf("unable to parse port: %w", parsePortErr)
	}

	config.ConnConfig.Database = cfg.Database
	config.ConnConfig.Host = cfg.Host
	config.ConnConfig.User = cfg.User
	config.ConnConfig.Password = cfg.Password
	config.ConnConfig.Port = uint16(port)

	pool, poolErr := pgxpool.NewWithConfig(ctx, config)
	if poolErr != nil {
		return nil, fmt.Errorf("create new postgres pool: %w", poolErr)
	}

	if poolErr := pool.Ping(ctx); poolErr != nil {
		pool.Close()
		return nil, fmt.Errorf("unable to connect to database: %s", poolErr)
	}

	return pool, nil
}

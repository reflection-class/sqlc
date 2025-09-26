package api

import (
	"context"
	"github.com/sqlc-dev/sqlc/internal/cmd"
	"github.com/sqlc-dev/sqlc/internal/config"
	"github.com/sqlc-dev/sqlc/internal/opts"
)

type Options = cmd.Options
type Env = cmd.Env

type Config = config.Config
type Server = config.Server
type Database = config.Database
type Engine = config.Engine
type SQL = config.SQL

type Debug = opts.Debug

func Generate(ctx context.Context, dir, fileName string, opt *Options) (map[string]string, error) {
	return cmd.Generate(ctx, dir, fileName, opt)
}

func Verify(ctx context.Context, dir, fileName string, opt *Options) error {
	return cmd.Verify(ctx, dir, fileName, opt)
}

func Vet(ctx context.Context, dir, fileName string, opt *Options) error {
	return cmd.Vet(ctx, dir, fileName, opt)
}

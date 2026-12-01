// Package rdsdb opens a pgx pool to RDS using IAM database authentication.
package rdsdb

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/rds/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config builds a pool config whose every new connection gets a fresh IAM
// token. user is a database role that was granted rds_iam; caFile is the RDS
// CA bundle (global-bundle.pem).
func Config(awsCfg aws.Config, host, user, dbname, caFile string) (*pgxpool.Config, error) {
	dsn := fmt.Sprintf("host=%s port=5432 user=%s dbname=%s sslmode=verify-full sslrootcert=%s",
		host, user, dbname, caFile)
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	cfg.BeforeConnect = func(ctx context.Context, cc *pgx.ConnConfig) error {
		token, err := auth.BuildAuthToken(ctx, fmt.Sprintf("%s:5432", host),
			awsCfg.Region, user, awsCfg.Credentials)
		if err != nil {
			return fmt.Errorf("build rds auth token: %w", err)
		}
		cc.Password = token
		return nil
	}
	return cfg, nil
}

func Open(ctx context.Context, awsCfg aws.Config, host, user, dbname, caFile string) (*pgxpool.Pool, error) {
	cfg, err := Config(awsCfg, host, user, dbname, caFile)
	if err != nil {
		return nil, err
	}
	return pgxpool.NewWithConfig(ctx, cfg)
}

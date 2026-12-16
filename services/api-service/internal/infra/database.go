// Package infra abre as conexões da api-service.
package infra

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/TechChallengeFase1/hackathon-fiapx/services/api-service/migrations"
)

// Database são os dados de conexão com o PostgreSQL.
type Database struct {
	Host, Port, User, Password, Name string
}

// URL monta o endereço escapando usuário e senha.
func (d Database) URL() string {
	return (&url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   net.JoinHostPort(d.Host, d.Port),
		Path:   d.Name,
		// Rede interna do Compose e do cluster, sem TLS.
		RawQuery: "sslmode=disable",
	}).String()
}

// Connect abre o pool e aplica as migrations pendentes. O golang-migrate usa um
// bloqueio no banco, então várias réplicas podem subir ao mesmo tempo.
func Connect(ctx context.Context, database Database) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, database.URL())
	if err != nil {
		return nil, fmt.Errorf("configurar banco: %w", err)
	}
	if err := applyMigrations(pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("aplicar migrations: %w", err)
	}
	return pool, nil
}

func applyMigrations(pool *pgxpool.Pool) error {
	source, err := iofs.New(migrations.Files, ".")
	if err != nil {
		return err
	}
	driver, err := migratepgx.WithInstance(stdlib.OpenDBFromPool(pool), &migratepgx.Config{})
	if err != nil {
		return err
	}
	migrator, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		return err
	}
	defer migrator.Close()

	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

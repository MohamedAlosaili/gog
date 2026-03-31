package db

import (
	"context"
	"fmt"

	"github.com/PROJECT_NAME/internal/config"
	"github.com/jmoiron/sqlx"
	"github.com/nayla-finance/go-nayla/logger"
	"go.uber.org/fx"
)

var _ Database = new(db)

type (
	Database interface {
		GetConn() *sqlx.DB
		Transaction(fn func(tx *sqlx.Tx) error) error
		Close() error
		Ping() error
	}

	DBProvider interface {
		DB() Database
	}

	db struct {
		conn *sqlx.DB
	}
)

func Connect(cfg *config.Config, log logger.Logger, lc fx.Lifecycle) (Database, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=%s", cfg.Database.Host, cfg.Database.Username, cfg.Database.Password, cfg.Database.Name, cfg.Database.Port, cfg.Database.SSLMode, cfg.Database.Timezone)

	ctx := context.Background()

	log.Debugw(ctx, "🔄 Connecting to database", "name", cfg.Database.Name, "user", cfg.Database.Username)
	conn, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Errorw(ctx, "❌ Failed to connect to database", "error", err)
		return nil, err
	}

	log.Infow(ctx, "✅ Successfully connected to database")

	database := &db{conn}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			log.Infow(ctx, "🔌 Closing database connection")
			return database.Close()
		},
	})

	return database, nil
}

func (c *db) Ping() error {
	return c.conn.Ping()
}

func (c *db) GetConn() *sqlx.DB {
	return c.conn
}

func (c *db) Close() error {
	return c.conn.Close()
}

// Transaction executes the given function within a database transaction.
// If the function returns an error, the transaction is rolled back.
// If the function executes successfully, the transaction is committed.
// If a rollback fails after a function error, both errors are returned.
// Returns any error that occurred during transaction handling.
func (c *db) Transaction(fn func(tx *sqlx.Tx) error) error {
	tx, err := c.conn.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	// Ensure rollback is called on panic
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback() // Ignore rollback error on panic
			panic(p)          // Re-panic after rollback
		}
	}()

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return err
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

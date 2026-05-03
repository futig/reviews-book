package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"
	ydb "github.com/ydb-platform/ydb-go-sdk/v3"
	"github.com/ydb-platform/ydb-go-yc"

	"github.com/futig/guestbook/internal/model"
)

type Repository struct {
	db *sql.DB
}

// credentials returns metadata-based credentials when running inside Yandex Cloud,
// or falls back to an explicit IAM token from YDB_ACCESS_TOKEN_CREDENTIALS for local use.
func credentials() ydb.Option {
	if token := os.Getenv("YDB_ACCESS_TOKEN_CREDENTIALS"); token != "" {
		return ydb.WithAccessTokenCredentials(token)
	}
	return yc.WithMetadataCredentials()
}

func New(ctx context.Context, endpoint, database string) (*Repository, error) {
	dsn := endpoint + database

	driver, err := ydb.Open(ctx, dsn, credentials())
	if err != nil {
		return nil, fmt.Errorf("open ydb driver: %w", err)
	}

	connector, err := ydb.Connector(driver)
	if err != nil {
		return nil, fmt.Errorf("create connector: %w", err)
	}

	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	db.SetConnMaxIdleTime(time.Minute)

	if err = db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return &Repository{db: db}, nil
}

func (r *Repository) InitSchema(ctx context.Context) error {
	_, err := r.db.ExecContext(
		ydb.WithQueryMode(ctx, ydb.SchemeQueryMode),
		`CREATE TABLE IF NOT EXISTS messages (
			id         Utf8,
			author     Utf8,
			message    Utf8,
			created_at Timestamp,
			PRIMARY KEY (id)
		);`,
	)
	return err
}

func (r *Repository) ListMessages(ctx context.Context) ([]model.Message, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, author, message, created_at
		 FROM messages
		 ORDER BY created_at DESC
		 LIMIT 100;`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	msgs := make([]model.Message, 0)
	for rows.Next() {
		var m model.Message
		if err := rows.Scan(&m.ID, &m.Author, &m.Message, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

func (r *Repository) AddMessage(ctx context.Context, author, message string) (model.Message, error) {
	m := model.Message{
		ID:        uuid.New().String(),
		Author:    author,
		Message:   message,
		CreatedAt: time.Now().UTC(),
	}
	_, err := r.db.ExecContext(ctx,
		`UPSERT INTO messages (id, author, message, created_at)
		 VALUES ($id, $author, $message, $created_at);`,
		sql.Named("id", m.ID),
		sql.Named("author", m.Author),
		sql.Named("message", m.Message),
		sql.Named("created_at", m.CreatedAt),
	)
	return m, err
}

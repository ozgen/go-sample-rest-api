package db

import (
	"context"
	"database/sql"
)

// SQLDB implements the DB interface using an *sql.DB object
type SQLDB struct {
	db *sql.DB
}

// NewSQLDB creates a new SQLDB
func NewSQLDB(db *sql.DB) *SQLDB {
	return &SQLDB{db: db}
}

// QueryContext executes a SQL query that returns rows, typically a SELECT
func (d *SQLDB) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return d.db.QueryContext(ctx, query, args...)
}

// QueryRowContext executes a SQL query that is expected to return at most one row
func (d *SQLDB) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return d.db.QueryRowContext(ctx, query, args...)
}

// ExecContext executes a SQL query that doesn't return rows, typically an INSERT, UPDATE, or DELETE
func (d *SQLDB) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return d.db.ExecContext(ctx, query, args...)
}

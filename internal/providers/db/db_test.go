package db

import (
	"go-sample-rest-api/config"
	"net"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestNewPostgresStorageConnUnavailable(t *testing.T) {
	conn, err := NewPostgresStorageConn(config.Config{
		DBHost: t.TempDir(),
		DBPort: "5432",
		DBName: "test",
		DBUser: "test",
	})
	require.Nil(t, conn)
	var dialError *net.OpError
	require.ErrorAs(t, err, &dialError)
	require.Equal(t, "dial", dialError.Op)
}

func TestSQLDBQueryContext(t *testing.T) {
	conn, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	const query = "SELECT name FROM users WHERE id = $1"
	mock.ExpectQuery("^SELECT name FROM users WHERE id = \\$1$").WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("example")).RowsWillBeClosed()

	rows, err := NewSQLDB(conn).QueryContext(t.Context(), query, 1)
	require.NoError(t, err)
	defer rows.Close()
	require.True(t, rows.Next())
	var name string
	require.NoError(t, rows.Scan(&name))
	require.Equal(t, "example", name)
	require.False(t, rows.Next())
	require.NoError(t, rows.Err())
	require.NoError(t, mock.ExpectationsWereMet())
}

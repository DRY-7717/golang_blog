package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type mockQueryResponse struct {
	cols         []string
	rows         [][]driver.Value
	rowsAffected int64
	lastInsertID int64
	err          error
}

type mockStep struct {
	match func(query string) bool
	resp  mockQueryResponse
}

type mockDBState struct {
	mu    sync.Mutex
	steps []mockStep
}

func (s *mockDBState) next(query string) mockQueryResponse {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, step := range s.steps {
		if step.match == nil || step.match(query) {
			s.steps = append(s.steps[:i], s.steps[i+1:]...)
			return step.resp
		}
	}
	return mockQueryResponse{}
}

type mockConnector struct {
	state *mockDBState
}

func (c *mockConnector) Connect(ctx context.Context) (driver.Conn, error) {
	return &mockConn{state: c.state}, nil
}

func (c *mockConnector) Driver() driver.Driver {
	return &mockDriver{state: c.state}
}

type mockDriver struct {
	state *mockDBState
}

func (d *mockDriver) Open(name string) (driver.Conn, error) {
	return &mockConn{state: d.state}, nil
}

type mockConn struct {
	state *mockDBState
}

func (c *mockConn) Prepare(query string) (driver.Stmt, error) { return nil, nil }
func (c *mockConn) Close() error                              { return nil }
func (c *mockConn) Begin() (driver.Tx, error)                 { return &mockTx{}, nil }

func (c *mockConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	resp := c.state.next(query)
	if resp.err != nil {
		return nil, resp.err
	}
	return &mockRows{cols: resp.cols, rows: resp.rows}, nil
}

func (c *mockConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	resp := c.state.next(query)
	if resp.err != nil {
		return nil, resp.err
	}
	return mockResult{lastInsertID: resp.lastInsertID, rowsAffected: resp.rowsAffected}, nil
}

func (c *mockConn) Ping(ctx context.Context) error { return nil }

type mockTx struct{}

func (t *mockTx) Commit() error   { return nil }
func (t *mockTx) Rollback() error { return nil }

type mockResult struct {
	lastInsertID int64
	rowsAffected int64
}

func (r mockResult) LastInsertId() (int64, error) { return r.lastInsertID, nil }
func (r mockResult) RowsAffected() (int64, error) { return r.rowsAffected, nil }

type mockRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *mockRows) Columns() []string { return r.cols }
func (r *mockRows) Close() error      { return nil }
func (r *mockRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	row := r.rows[r.idx]
	for i := range dest {
		if i < len(row) {
			dest[i] = row[i]
		}
	}
	r.idx++
	return nil
}

func newMockGormDB(t *testing.T, steps ...mockStep) *gorm.DB {
	t.Helper()
	state := &mockDBState{steps: steps}
	sqlDB := sql.OpenDB(&mockConnector{state: state})
	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		SkipDefaultTransaction: true,
		Logger:                 logger.Discard,
	})
	require.NoError(t, err, fmt.Sprintf("failed to open mock gorm db"))
	return db
}


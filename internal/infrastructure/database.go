package infrastructure
import (
	"context"
	"fmt"
	"time"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)
type Database struct {
	pool *pgxpool.Pool
	logger *logrus.Logger
}
func NewDatabase(dsn string, logger *logrus.Logger) (*Database, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}
	config.MaxConns = 20
	config.MinConns = 5
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = time.Minute * 30
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("failed to create database pool: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	return &Database{
		pool:   pool,
		logger: logger,
	}, nil
}
func (db *Database) Close() {
	db.pool.Close()
}
func (db *Database) GetPool() *pgxpool.Pool {
	return db.pool
}
type Transaction struct {
	tx      pgx.Tx
	logger  *logrus.Logger
}
func (db *Database) Begin(ctx context.Context) (*Transaction, error) {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	return &Transaction{
		tx:     tx,
		logger: db.logger,
	}, nil
}
func (t *Transaction) Commit() error {
	if err := t.tx.Commit(context.Background()); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
func (t *Transaction) Rollback() error {
	if err := t.tx.Rollback(context.Background()); err != nil {
		return fmt.Errorf("failed to rollback transaction: %w", err)
	}
	return nil
}
func (t *Transaction) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	return t.tx.Exec(ctx, sql, args...)
}
func (t *Transaction) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	return t.tx.Query(ctx, sql, args...)
}
func (t *Transaction) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	return t.tx.QueryRow(ctx, sql, args...)
}
func (t *Transaction) GetTx() pgx.Tx {
	return t.tx
}
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}
	if pgErr, ok := err.(*pgconn.PgError); ok {
		switch pgErr.Code {
		case "40001": 
			return true
		case "40P01": 
			return true
		case "08006": 
			return true
		}
	}
	return false
}
func ExecuteWithRetry(ctx context.Context, fn func() error, maxRetries int) error {
	var lastErr error
	for i := 0; i <= maxRetries; i++ {
		if i > 0 {
			backoff := time.Duration(1<<uint(i-1)) * 100 * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}
		err := fn()
		if err == nil {
			return nil
		}
		lastErr = err
		if !IsRetryableError(err) {
			return err
		}
	}
	return fmt.Errorf("operation failed after %d retries: %w", maxRetries, lastErr)
}
func GetOffset(page, pageSize int) int {
	if page <= 0 {
		page = 1
	}
	return (page - 1) * pageSize
}
func GetTotalPages(total int64, pageSize int) int {
	if pageSize <= 0 {
		return 1
	}
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}
	return pages
}
type NullableUUID struct {
	UUID  string
	Valid bool
}
func (n *NullableUUID) Scan(value interface{}) error {
	if value == nil {
		n.UUID, n.Valid = "", false
		return nil
	}
	switch v := value.(type) {
	case string:
		n.UUID, n.Valid = v, true
		return nil
	case []byte:
		n.UUID, n.Valid = string(v), true
		return nil
	}
	return fmt.Errorf("cannot scan %T into NullableUUID", value)
}
type NullableTime struct {
	Time  time.Time
	Valid bool
}
func (n *NullableTime) Scan(value interface{}) error {
	if value == nil {
		n.Time, n.Valid = time.Time{}, false
		return nil
	}
	switch v := value.(type) {
	case time.Time:
		n.Time, n.Valid = v, true
		return nil
	}
	return fmt.Errorf("cannot scan %T into NullableTime", value)
}
type NullableString struct {
	String string
	Valid  bool
}
func (n *NullableString) Scan(value interface{}) error {
	if value == nil {
		n.String, n.Valid = "", false
		return nil
	}
	switch v := value.(type) {
	case string:
		n.String, n.Valid = v, true
		return nil
	case []byte:
		n.String, n.Valid = string(v), true
		return nil
	}
	return fmt.Errorf("cannot scan %T into NullableString", value)
}
type NullableInt struct {
	Int   int
	Valid bool
}
func (n *NullableInt) Scan(value interface{}) error {
	if value == nil {
		n.Int, n.Valid = 0, false
		return nil
	}
	switch v := value.(type) {
	case int64:
		n.Int, n.Valid = int(v), true
		return nil
	case int32:
		n.Int, n.Valid = int(v), true
		return nil
	case int:
		n.Int, n.Valid = v, true
		return nil
	}
	return fmt.Errorf("cannot scan %T into NullableInt", value)
}
type NullableBool struct {
	Bool  bool
	Valid bool
}
func (n *NullableBool) Scan(value interface{}) error {
	if value == nil {
		n.Bool, n.Valid = false, false
		return nil
	}
	switch v := value.(type) {
	case bool:
		n.Bool, n.Valid = v, true
		return nil
	}
	return fmt.Errorf("cannot scan %T into NullableBool", value)
}

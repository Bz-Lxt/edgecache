package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"github.com/Bz-Lxt/edgecache/clock"

	_ "modernc.org/sqlite"
)

// DB 包装 SQLite 连接与业务时钟。
type DB struct {
	sql   *sql.DB
	clock clock.Clock
	path  string
}

// Open 打开（或创建）SQLite 数据库，启用 WAL 模式以支持进程被杀死后恢复。
func Open(path string, clk clock.Clock) (*DB, error) {
	if clk == nil {
		clk = clock.Beijing{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if _, err := sqlDB.Exec(`PRAGMA synchronous=NORMAL;`); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if _, err := sqlDB.Exec(`PRAGMA busy_timeout=5000;`); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if _, err := sqlDB.Exec(schemaSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{sql: sqlDB, clock: clk, path: path}, nil
}

// Close 关闭数据库连接。
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// SQL 返回底层连接，便于高级用法。
func (db *DB) SQL() *sql.DB { return db.sql }

// Clock 返回业务时钟。
func (db *DB) Clock() clock.Clock { return db.clock }

// Path 返回数据库文件路径。
func (db *DB) Path() string { return db.path }

// SetMeta 写入或更新一条 meta 键值。
func (db *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Meta 读取一条 meta 值，缺失返回空串。
func (db *DB) Meta(ctx context.Context, key string) (string, error) {
	var v string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}

// AllMeta 返回全部 meta 键值对。
func (db *DB) AllMeta(ctx context.Context) (map[string]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT key, value FROM meta`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

package store

import (
	"context"

	"github.com/Bz-Lxt/edgecache/types"
)

// PutError 写入一条最近错误记录。
func (db *DB) PutError(ctx context.Context, e types.LayerError) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO errors(stamp,op,key,layer,reason) VALUES(?,?,?,?,?)`,
		e.Stamp, e.Op, e.Key, e.Layer, e.Reason)
	return err
}

// RecentErrors 返回最近 limit 条错误，按时间倒序。
func (db *DB) RecentErrors(ctx context.Context, limit int) ([]types.LayerError, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,stamp,op,key,layer,reason FROM errors ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.LayerError
	for rows.Next() {
		var e types.LayerError
		if err := rows.Scan(&e.ID, &e.Stamp, &e.Op, &e.Key, &e.Layer, &e.Reason); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// CountErrors 返回错误总数。
func (db *DB) CountErrors(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM errors`).Scan(&n)
	return n, err
}

// ClearErrors 清空错误表。
func (db *DB) ClearErrors(ctx context.Context) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM errors`)
	return err
}

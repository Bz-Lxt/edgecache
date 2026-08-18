package store

import "context"

// BatchPut 在一个事务里写入多条条目，任一失败回滚。
func (db *DB) BatchPut(ctx context.Context, entries []Entry) error {
	if db == nil || db.sql == nil {
		return ErrClosed
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO entries(
		key,layer,value,ttl,expires,created,updated,hits,generation,pinned,etag,seg)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(key) DO UPDATE SET
			layer=excluded.layer, value=excluded.value, ttl=excluded.ttl,
			expires=excluded.expires, created=excluded.created, updated=excluded.updated,
			hits=excluded.hits, generation=excluded.generation, pinned=excluded.pinned,
			etag=excluded.etag, seg=excluded.seg`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	for _, e := range entries {
		if _, err := stmt.ExecContext(ctx, e.Key, e.Layer, e.Value, e.TTL, e.Expires,
			e.Created, e.Updated, e.Hits, e.Generation, pinned(e.Pinned), e.ETag, e.Segment); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// BatchDelete 在一个事务里删除多个键。
func (db *DB) BatchDelete(ctx context.Context, keys []string) error {
	if db == nil || db.sql == nil {
		return ErrClosed
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `DELETE FROM entries WHERE key=?`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	for _, k := range keys {
		if _, err := stmt.ExecContext(ctx, k); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// Entry is a re-export alias so callers of batch helpers don't need the types package.
type Entry = entryAlias

// entryAlias mirrors types.Entry via a local struct to avoid an import cycle.
type entryAlias struct {
	Key        string
	Value      []byte
	Layer      int
	TTL        int
	Expires    string
	Created    string
	Updated    string
	Hits       int64
	Generation uint64
	Pinned     bool
	ETag       string
	Segment    string
}

package store

import "context"

// PutGeneration 写入一条世代记录。
func (db *DB) PutGeneration(ctx context.Context, id int64, created, note string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO generations(id,created,note) VALUES(?,?,?)
		ON CONFLICT(id) DO UPDATE SET created=excluded.created, note=excluded.note`, id, created, note)
	return err
}

// CurrentGeneration 返回最大世代号，没有则返回 0。
func (db *DB) CurrentGeneration(ctx context.Context) (uint64, error) {
	var n uint64
	err := db.sql.QueryRowContext(ctx, `SELECT COALESCE(MAX(id),0) FROM generations`).Scan(&n)
	return n, err
}

// ListGenerations 返回全部世代记录，按 id 升序。
func (db *DB) ListGenerations(ctx context.Context) ([]struct {
	ID      int64
	Created string
	Note    string
}, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT id, created, note FROM generations ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []struct {
		ID      int64
		Created string
		Note    string
	}
	for rows.Next() {
		var r struct {
			ID      int64
			Created string
			Note    string
		}
		if err := rows.Scan(&r.ID, &r.Created, &r.Note); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

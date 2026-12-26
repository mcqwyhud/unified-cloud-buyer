package purchase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// SQLiteStore provides cross-process idempotency for processes sharing one database file.
type SQLiteStore struct { db *sql.DB }

func OpenSQLiteStore(filename string) (*SQLiteStore, error) {
	if filename == "" { return nil, errors.New("SQLite database path is required") }
	absolute, err := filepath.Abs(filename)
	if err != nil { return nil, fmt.Errorf("resolve SQLite database path: %w", err) }
	dsnPath := absolute
	if filepath.Separator == '\\' { dsnPath = "/" + filepath.ToSlash(absolute) }
	dsn := (&url.URL{Scheme:"file", Path:dsnPath}).String() + "?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil { return nil, fmt.Errorf("open SQLite database: %w", err) }
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(8)
	db.SetConnMaxLifetime(0)
	store := &SQLiteStore{db:db}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil { db.Close(); return nil, fmt.Errorf("connect SQLite database: %w", err) }
	const schema = `CREATE TABLE IF NOT EXISTS purchases (
		idempotency_key TEXT PRIMARY KEY,
		request_hash TEXT NOT NULL,
		status TEXT NOT NULL CHECK(status IN ('reserved','submitting','accepted','provisioning','fulfilled','rejected','result_unknown')),
		owner_token TEXT NOT NULL,
		result_json BLOB,
		error_message TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`
	if _, err := db.ExecContext(ctx, schema); err != nil { db.Close(); return nil, fmt.Errorf("initialize purchase database: %w", err) }
	if err:=os.Chmod(absolute,0600); err!=nil { db.Close(); return nil,fmt.Errorf("secure SQLite database permissions: %w",err) }
	return store, nil
}

func (s *SQLiteStore) Claim(ctx context.Context, key, hash string) (IdempotencyRecord, bool, error) {
	token, err := newOwnerToken()
	if err != nil { return IdempotencyRecord{}, false, err }
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(ctx, `INSERT INTO purchases(idempotency_key,request_hash,status,owner_token,created_at,updated_at)
		VALUES(?,?,'reserved',?,?,?) ON CONFLICT(idempotency_key) DO NOTHING`, key, hash, token, now, now)
	if err != nil { return IdempotencyRecord{}, false, fmt.Errorf("claim purchase idempotency key: %w", err) }
	inserted, err := result.RowsAffected()
	if err != nil { return IdempotencyRecord{}, false, err }
	record, err := s.Get(ctx, key)
	if err != nil { return IdempotencyRecord{}, false, err }
	if inserted == 1 { return record, true, nil }
	if record.RequestHash != hash { return IdempotencyRecord{}, false, ErrIdempotencyConflict }
	if record.Status == "reserved" && time.Since(record.UpdatedAt) > reservationLease {
		now = time.Now().UTC().Format(time.RFC3339Nano)
		takeover, updateErr := s.db.ExecContext(ctx, `UPDATE purchases SET owner_token=?,updated_at=?
			WHERE idempotency_key=? AND request_hash=? AND status='reserved' AND owner_token=? AND updated_at=?`,
			token, now, key, hash, record.OwnerToken, record.UpdatedAt.Format(time.RFC3339Nano))
		if updateErr != nil { return IdempotencyRecord{}, false, updateErr }
		n, rowsErr := takeover.RowsAffected()
		if rowsErr != nil { return IdempotencyRecord{}, false, rowsErr }
		if n == 1 {
			record, err = s.Get(ctx,key)
			return record, true, err
		}
		record, err = s.Get(ctx,key)
		if err != nil { return IdempotencyRecord{}, false, err }
	}
	return record, false, nil
}

func (s *SQLiteStore) Get(ctx context.Context, key string) (IdempotencyRecord, error) {
	var r IdempotencyRecord
	var updatedAt string
	err := s.db.QueryRowContext(ctx, `SELECT idempotency_key,request_hash,status,owner_token,result_json,error_message,updated_at
		FROM purchases WHERE idempotency_key=?`, key).Scan(&r.Key,&r.RequestHash,&r.Status,&r.OwnerToken,&r.ResultJSON,&r.ErrorMessage,&updatedAt)
	if errors.Is(err,sql.ErrNoRows) { return IdempotencyRecord{},ErrIdempotencyNotFound }
	if err != nil { return IdempotencyRecord{}, err }
	r.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil { return IdempotencyRecord{}, fmt.Errorf("parse purchase updated_at: %w",err) }
	return r, nil
}

func (s *SQLiteStore) MarkSubmitting(ctx context.Context, key, token string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE purchases SET status='submitting',updated_at=?
		WHERE idempotency_key=? AND owner_token=? AND status='reserved'`, time.Now().UTC().Format(time.RFC3339Nano), key, token)
	if err != nil { return err }
	n, err := result.RowsAffected()
	if err != nil { return err }
	if n != 1 { return ErrPurchaseInProgress }
	return nil
}

func (s *SQLiteStore) Complete(ctx context.Context, key, token, status string, payload []byte, message string) error {
	switch status {
	case "accepted","provisioning","fulfilled","rejected","result_unknown":
	default: return fmt.Errorf("invalid terminal purchase status %q", status)
	}
	result, err := s.db.ExecContext(ctx, `UPDATE purchases SET status=?,result_json=?,error_message=?,updated_at=?
		WHERE idempotency_key=? AND owner_token=? AND status IN ('reserved','submitting')`,
		status, nullableBytes(payload), message, time.Now().UTC().Format(time.RFC3339Nano), key, token)
	if err != nil { return err }
	n, err := result.RowsAffected()
	if err != nil { return err }
	if n != 1 { return ErrPurchaseInProgress }
	return nil
}

func nullableBytes(b []byte) any { if len(b)==0 { return nil }; return b }

func (s *SQLiteStore) Release(ctx context.Context, key, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM purchases WHERE idempotency_key=? AND owner_token=? AND status='reserved'`, key, token)
	return err
}

func (s *SQLiteStore) Close() error { return s.db.Close() }

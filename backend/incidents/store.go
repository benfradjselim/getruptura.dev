package incidents

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite" // pure Go driver, no cgo
)

// Stored is a response with the id and time the store gave it.
type Stored struct {
	ID        int64
	CreatedAt time.Time
	Response
}

// Store keeps the responses.
type Store interface {
	// InsertUnderLimit stores r unless limit answers or more arrived since
	// that time; the count and the insert are atomic.
	InsertUnderLimit(ctx context.Context, r Response, since time.Time, limit int) (id int64, accepted bool, err error)
	All(ctx context.Context) ([]Stored, error)
	// Delete removes the responses with these ids or this e-mail and returns
	// how many went.
	Delete(ctx context.Context, ids []int64, email string) (int64, error)
}

// timeFormat sorts as text in time order, so created_at compares as a string.
const timeFormat = "2006-01-02T15:04:05Z"

const schema = `CREATE TABLE IF NOT EXISTS incident_responses (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	created_at TEXT NOT NULL,
	lang TEXT NOT NULL, ref TEXT NOT NULL, sector TEXT NOT NULL, country TEXT NOT NULL,
	platforms TEXT NOT NULL, clusters TEXT NOT NULL, incident TEXT NOT NULL, scope TEXT NOT NULL,
	discovered TEXT NOT NULL, detect_delay TEXT NOT NULL, resolve_delay TEXT NOT NULL,
	resolution TEXT NOT NULL, warning_signs TEXT NOT NULL, warning_detail TEXT NOT NULL,
	helped TEXT NOT NULL, wants_results INTEGER NOT NULL, wants_call INTEGER NOT NULL, email TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS incident_responses_created ON incident_responses (created_at)`

const columns = `lang, ref, sector, country, platforms, clusters, incident, scope, discovered,
	detect_delay, resolve_delay, resolution, warning_signs, warning_detail, helped, wants_results, wants_call, email`

// SQLiteStore keeps the responses in one SQLite file. One connection
// serialises every query, which is plenty for a survey and makes the
// count-then-insert of the rate limit atomic.
type SQLiteStore struct {
	db  *sql.DB
	now func() time.Time
}

// OpenSQLite opens (or creates) the database file and its table.
func OpenSQLite(ctx context.Context, path string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)")
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("create table: %w", err)
	}
	return &SQLiteStore{db: db, now: time.Now}, nil
}

// Close closes the database.
func (s *SQLiteStore) Close() error { return s.db.Close() }

func (s *SQLiteStore) InsertUnderLimit(ctx context.Context, r Response, since time.Time, limit int) (int64, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, false, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // no-op after commit
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM incident_responses WHERE created_at >= ?`,
		since.UTC().Format(timeFormat)).Scan(&n); err != nil {
		return 0, false, fmt.Errorf("count: %w", err)
	}
	if n >= limit {
		return 0, false, nil
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO incident_responses (created_at, `+columns+`)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		s.now().UTC().Format(timeFormat), r.Lang, r.Ref, r.Sector, r.Country, strings.Join(r.Platforms, ","), r.Clusters,
		r.Incident, r.Scope, r.Discovered, r.DetectDelay, r.ResolveDelay, r.Resolution, r.WarningSigns, r.WarningDetail,
		r.Helped, r.WantsResults, r.WantsCall, r.Email)
	if err != nil {
		return 0, false, fmt.Errorf("insert: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, false, fmt.Errorf("insert id: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, false, fmt.Errorf("commit: %w", err)
	}
	return id, true, nil
}

func (s *SQLiteStore) All(ctx context.Context) ([]Stored, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, created_at, `+columns+` FROM incident_responses ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("select: %w", err)
	}
	defer rows.Close()
	var out []Stored
	for rows.Next() {
		var st Stored
		var created, platforms string
		if err := rows.Scan(&st.ID, &created, &st.Lang, &st.Ref, &st.Sector, &st.Country, &platforms, &st.Clusters,
			&st.Incident, &st.Scope, &st.Discovered, &st.DetectDelay, &st.ResolveDelay, &st.Resolution,
			&st.WarningSigns, &st.WarningDetail, &st.Helped, &st.WantsResults, &st.WantsCall, &st.Email); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		if st.CreatedAt, err = time.Parse(timeFormat, created); err != nil {
			return nil, fmt.Errorf("row %d: %w", st.ID, err)
		}
		if platforms != "" {
			st.Platforms = strings.Split(platforms, ",")
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) Delete(ctx context.Context, ids []int64, email string) (int64, error) {
	var conds []string
	var args []any
	if len(ids) > 0 {
		conds = append(conds, "id IN (?"+strings.Repeat(",?", len(ids)-1)+")")
		for _, id := range ids {
			args = append(args, id)
		}
	}
	if email != "" {
		conds = append(conds, "lower(email) = lower(?)")
		args = append(args, email)
	}
	if len(conds) == 0 {
		return 0, nil
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM incident_responses WHERE `+strings.Join(conds, " OR "), args...)
	if err != nil {
		return 0, fmt.Errorf("delete: %w", err)
	}
	return res.RowsAffected()
}

// Backup writes a consistent copy of the database to path, which must not
// exist yet.
func (s *SQLiteStore) Backup(ctx context.Context, path string) error {
	if _, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, path); err != nil {
		return fmt.Errorf("backup to %s: %w", path, err)
	}
	return nil
}

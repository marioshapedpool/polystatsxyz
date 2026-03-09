package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("error opening db: %w", err)
	}

	_, err = conn.Exec(`
		CREATE TABLE IF NOT EXISTS share_codes (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			code      TEXT UNIQUE NOT NULL,
			demo_path TEXT,
			seen_at   DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS meta (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);
	`)
	if err != nil {
		return nil, fmt.Errorf("error creating tables: %w", err)
	}

	log.Println("[db] SQLite inicializado en", path)
	return &DB{conn: conn}, nil
}

// GetLastCode devuelve el último share code conocido (o "" si no hay ninguno)
func (d *DB) GetLastCode() (string, error) {
	var code string
	err := d.conn.QueryRow(`SELECT value FROM meta WHERE key = 'last_code'`).Scan(&code)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return code, err
}

// SaveCode guarda un nuevo share code y actualiza last_code
func (d *DB) SaveCode(code string) error {
	_, err := d.conn.Exec(
		`INSERT OR IGNORE INTO share_codes (code) VALUES (?)`, code,
	)
	if err != nil {
		return err
	}

	_, err = d.conn.Exec(
		`INSERT INTO meta (key, value) VALUES ('last_code', ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		code,
	)
	return err
}

// IsNew devuelve true si el code NO estaba guardado antes
func (d *DB) IsNew(code string) (bool, error) {
	var count int
	err := d.conn.QueryRow(`SELECT COUNT(*) FROM share_codes WHERE code = ?`, code).Scan(&count)
	return count == 0, err
}

func (d *DB) Close() {
	d.conn.Close()
}

// GetCodesWithoutDemo devuelve todos los share codes que aún no tienen demo descargada
func (d *DB) GetCodesWithoutDemo() ([]string, error) {
	rows, err := d.conn.Query(`
		SELECT code FROM share_codes
		WHERE demo_path IS NULL
		ORDER BY seen_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	return codes, rows.Err()
}

// MarkDemoDownloaded guarda el path local de la demo para un share code
func (d *DB) MarkDemoDownloaded(code, demPath string) error {
	_, err := d.conn.Exec(
		`UPDATE share_codes SET demo_path = ? WHERE code = ?`,
		demPath, code,
	)
	return err
}

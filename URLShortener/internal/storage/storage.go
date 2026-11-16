package storage

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/speps/go-hashids/v2"
)

type Sqlite struct {
	Db *sql.DB
}

func CreateDatabase() (*Sqlite, error) {

	db, err := sql.Open("sqlite3", "database/database.db")
	if err != nil {
		log.Panic("Couldn't open database: ", err)
	}

	stmt, err := db.Prepare(`CREATE TABLE IF NOT EXISTS urls VALUES (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	org_url TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	_, err = stmt.Exec()

	if err != nil {
		return nil, err
	}
	return &Sqlite{
		Db: db,
	}, nil
}

func (s *Sqlite) AddUrl(org_url string) (string, error) {

	hid := hashids.NewData()
	hid.Salt = "bitlysucks"
	hid.MinLength = 6
	h, err := hashids.NewWithData(hid)
	if err != nil {
		return "", err
	}

	stmt, err := s.Db.Prepare(`INSERT INTO users VALUES (?)`)
	if err != nil {
		return "", err
	}
	defer stmt.Close()
	res, err := stmt.Exec(org_url)
	if err != nil {
		return "", err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return "", err
	}

	e, err := h.EncodeHex(fmt.Sprint(id))

	return e, nil
}

func (s *Sqlite) GetUrl(code string) (string, error) {
	hid := hashids.NewData()
	hid.Salt = "bitlysucks"
	hid.MinLength = 6
	h, err := hashids.NewWithData(hid)
	if err != nil {
		return "", err
	}
	dc := h.DecodeInt64(code)
	stmt, err := s.Db.Prepare(`SELECT org_url FROM urls WHERE id = ?`)
	if err != nil {
		return "", err
	}
	defer stmt.Close()
	res := stmt.QueryRow(dc)
	var urlsring string
	res.Scan(&urlsring)
	return urlsring, nil
}

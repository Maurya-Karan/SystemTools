package storage

import (
	"context"
	"database/sql"

	"os"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/speps/go-hashids/v2"
)

type Sqlite struct {
	Db *sql.DB
}

type Hashing struct {
	Hash *hashids.HashID
}

func InitializeHash() *Hashing {
	hid := hashids.NewData()
	hid.Salt = os.Getenv("HASH_CODE")
	hid.MinLength = 6
	hs, err := hashids.NewWithData(hid)
	if err != nil {
		return nil
	}
	return &Hashing{
		Hash: hs,
	}
}

func CreateDatabase() (*Sqlite, error) {

	db, err := sql.Open("sqlite3", "database/database.db?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, err
	}

	stmt, err := db.Prepare(`CREATE TABLE IF NOT EXISTS urls (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	org_url TEXT UNIQUE NOT NULL,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	_, err = stmt.Exec()

	// sets starting id to 10000
	_, err = db.Exec(`
    INSERT INTO sqlite_sequence (name, seq) 
    SELECT 'urls', 9999 
    WHERE NOT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'urls');
`)

	if err != nil {
		return nil, err
	}
	return &Sqlite{
		Db: db,
	}, nil
}

func (s *Sqlite) AddUrl(org_url string, hs *Hashing, rdb *redis.Client, ctx context.Context) (string, error) {

	var id int64
	var err error

	err = s.Db.QueryRowContext(ctx, `
        INSERT INTO urls (org_url)
        VALUES (?)
        ON CONFLICT (org_url)
        DO UPDATE SET org_url = excluded.org_url
        RETURNING id
    `, org_url).Scan(&id)

	if err != nil {
		return "", err
	}

	e, err := hs.Hash.EncodeInt64([]int64{id})
	if err != nil {
		return "", err
	}

	if rdb != nil {
		rdb.Set(ctx, e, org_url, 24*time.Hour)
	}

	return e, nil
}

func (s *Sqlite) GetUrl(code string, hs *Hashing, rdb *redis.Client, ctx context.Context) (string, error) {

	if rdb != nil {
		res, err := rdb.Get(ctx, code).Result()
		if err == nil {
			//		log.Println("Accessed from redis: ", res)
			return res, nil

		} else {
			//		log.Println("(GetUrl) Error getting value from redis: ", err.Error())
		}
	}

	dc, err := hs.Hash.DecodeInt64WithError(code)
	if err != nil || len(dc) == 0 {
		return "", err
	}

	stmt, err := s.Db.Prepare(`SELECT org_url FROM urls WHERE id = ?`)
	if err != nil {
		return "", err
	}
	defer stmt.Close()
	qres := stmt.QueryRowContext(ctx, dc[0])

	var urlstring string
	err = qres.Scan(&urlstring)
	if err != nil {
		return "", err
	}
	if rdb != nil {
		rdb.Set(ctx, code, urlstring, 24*time.Hour)
	}

	return urlstring, nil
}

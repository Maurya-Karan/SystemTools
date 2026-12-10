package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"

	//	"fmt"

	//	"log"
	"net/http"
	"strings"
	"urlshortner/internal/storage"

	"github.com/redis/go-redis/v9"
)

type orgurl struct {
	Url string `json:"url"`
}

func Shorten(db *storage.Sqlite, rdb *redis.Client, hs *storage.Hashing) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req orgurl
		var trimUrl string
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			//			log.Println("Inavlid JSON Body: ", err.Error())
			http.Error(w, "Invalid JSON Body", http.StatusBadRequest)
			return
		}

		req.Url = strings.TrimSpace(req.Url)
		if req.Url == "" {
			http.Error(w, "Empty url provided", http.StatusBadRequest)
		}

		if strings.HasPrefix(req.Url, "http://") {
			//			log.Println("returning becoz of unsafe website.")
			http.Error(w, "Only https URLs are allowed", http.StatusBadRequest)
			return
		} else {
			trimUrl, _ = strings.CutPrefix(req.Url, "https://")
		}

		res, err := db.AddUrl(trimUrl, hs, rdb, r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		short_url := "localhost:5053/r/" + res

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(short_url)

	}
}

func Revert(s *storage.Sqlite, rdb *redis.Client, hs *storage.Hashing) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("id")

		res, err := s.GetUrl(code, hs, rdb, r.Context())
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, err.Error(), http.StatusNotFound)
			}
			http.Error(w, "Error getting the url", http.StatusInternalServerError)
			return
		}

		//		fmt.Print(res)
		if !strings.HasPrefix(res, "http://") && !strings.HasPrefix(res, "https://") {
			res = "https://" + res
		}
		//w.WriteHeader(http.StatusPermanentRedirect)
		http.Redirect(w, r, res, http.StatusFound)

	}
}

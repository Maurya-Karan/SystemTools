package handlers

import (
	"encoding/json"
	"net/http"
	"urlshortner/internal/storage"
)

func Shorten(db *storage.Sqlite) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		url := r.PathValue("url")

		res, err := db.AddUrl(url)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)

			json.NewEncoder(w).Encode(err.Error())
			return
		}

		short_url := "localhost:5053/" + res

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(short_url)

	}
}

func Revert(s *storage.Sqlite) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")

		result, err := s.GetUrl(code)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)

			json.NewEncoder(w).Encode(err.Error())
			return
		}

		http.Redirect(w, r, result, http.StatusFound)

	}
}

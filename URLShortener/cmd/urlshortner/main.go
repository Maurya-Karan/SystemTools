package urlshortner

import (
	"log"
	"net/http"
	"urlshortner/internal/handlers"
	"urlshortner/internal/storage"

	_ "github.com/mattn/go-sqlite3"
)

func main() {

	db, err := storage.CreateDatabase()
	if err != nil {
		log.Panic("Couldn't create table: ", err)
	}

	router := http.NewServeMux()

	router.HandleFunc("GET /api/{url}", handlers.Shorten(db))
	router.HandleFunc("GET /")

	server := http.Server{
		Addr:    "localhost:5053",
		Handler: router,
	}

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("Could not start the server: ", err)
		}
	}()

}

package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Path[1:]

		var originalURL string

		err := db.QueryRow(
			"SELECT original_url FROM urls WHERE short_code=$1",
			code,
		).Scan(&originalURL)

		if err != nil {
			http.Error(w, "Not found", 404)
			return
		}

		http.Redirect(w, r, originalURL, http.StatusFound)
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})

	log.Println("Redirect service running on :8080")
	http.ListenAndServe(":8080", nil)
}
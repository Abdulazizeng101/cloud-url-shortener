package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

type Request struct {
	URL string `json:"url"`
}

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/shorten", func(w http.ResponseWriter, r *http.Request) {
		var req Request
		json.NewDecoder(r.Body).Decode(&req)

		var code string = generateCode()

		_, err := db.Exec(
			"INSERT INTO urls(short_code, original_url) VALUES($1, $2)",
			code, req.URL,
		)

		if err != nil {
			http.Error(w, "DB error", 500)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"short": "/" + code,
		})
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})

	log.Println("Shortener running on :8080")
	http.ListenAndServe(":8080", nil)
}

func generateCode() string {
	return "abc123" // simplified for project
}
package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"
)

var db *sql.DB






type timeResponse struct {
	Time      string `json:"time"`
	Timestamp int64  `json:"timestamp"`
}

func currentTimeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	now := time.Now()
	resp := timeResponse{
		Time:      now.Format(time.RFC3339),
		Timestamp: now.Unix(),
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func main() {
	var err error
	db, err = sql.Open("sqlite", "file:app.db?_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("connect database: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/time", currentTimeHandler)
	mux.HandleFunc("/user", usersHandler)
	mux.HandleFunc("/save", saveUserHandler)
	mux.HandleFunc("/delete", deleteUserHandler)

	addr := ":8080"
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func main() {
	// Initialize database
	var err error
	db, err = sql.Open("sqlite3", "./blog.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Create tables
	err = createTables(db)
	if err != nil {
		log.Fatal(err)
	}

	// Initialize router
	r := mux.NewRouter()

	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Routes
	r.HandleFunc("/", homeHandler).Methods("GET")
	r.HandleFunc("/post/{id}", postHandler).Methods("GET")
	r.HandleFunc("/post", createPostHandler).Methods("GET", "POST")
	r.HandleFunc("/comment", createCommentHandler).Methods("POST")
	r.HandleFunc("/admin", adminHandler).Methods("GET")

	// AI Routes
	r.HandleFunc("/ai", aiChatHandler).Methods("GET")
	r.HandleFunc("/ai/chat", aiChatHandler).Methods("POST")
	r.HandleFunc("/ai/schema", aiSchemaHandler).Methods("GET")

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Blog server starting on port %s...\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

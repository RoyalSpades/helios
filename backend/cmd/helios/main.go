package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"helios/internal/api"
	"helios/internal/store"
)

func main() {
	_ = godotenv.Load(".env")

	dbURL := os.Getenv("HELIOS_DATABASE_URL")
	if dbURL == "" {
		log.Fatal("HELIOS_DATABASE_URL not set")	
	}
	db, err := store.Open(dbURL)
	if err != nil {
		log.Fatalf("db open: %v", err)
	}
	defer db.Close()

	r := api.Router(db)

	addr := os.Getenv("HELIOS_HTTP_ADDR")
	if addr == "" { addr = ":8081" }

	log.Printf("Helios API listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

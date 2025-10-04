package main

import (
	"log"
	"social-app-backend/internal/db"
	"social-app-backend/internal/env"
	"social-app-backend/internal/store"
)

func main() {
	addr := env.GetString("DB_ADDR", "postgres://admin:adminpassword@localhost:5432/postgres?sslmode=disable")
	log.Println("Connecting to DB with:", addr)
	conn, err := db.New("postgres://admin:adminpassword@localhost:5432/postgres?sslmode=disable", 3, 3, "15min")
	if err != nil {
		log.Panicln(err)
	}
	defer conn.Close()
	store := store.NewPostgresStorage(conn)
	err = db.Seed(store, conn)
	if err != nil {
		log.Panicln(err)
	}
}

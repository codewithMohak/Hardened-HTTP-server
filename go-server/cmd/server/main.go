package main

import (
	"go-server/internal/server"
	"log"
)

func main() {
	srv := server.New(":8080")

	log.Println("Listening on port 8080...")

	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}
